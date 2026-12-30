package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"maps"
	"net"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// fakeMongo speaks just enough of the MongoDB wire protocol for this app.
// Every counter reads 7 and there is one quote, plus any that get added.
type fakeMongo struct {
	addr  string
	delay atomic.Int64 // per command, in nanoseconds
	hang  atomic.Bool  // keep connections open but never answer
	ops   atomic.Int64 // app commands received

	mu     sync.Mutex
	quotes []bson.M // newest last
}

// sent returns the documents that came with a command: the driver puts them in
// a section of their own, after the command itself.
func sent(sections []byte) (docs []bson.M) {
	if len(sections) == 0 || sections[0] != 1 {
		return nil
	}
	for rest := sections[5+bytes.IndexByte(sections[5:], 0)+1:]; len(rest) > 4; {
		size := binary.LittleEndian.Uint32(rest)
		if int(size) > len(rest) {
			break // the checksum
		}
		var doc bson.M
		if err := bson.Unmarshal(rest[:size], &doc); err != nil {
			break
		}
		docs, rest = append(docs, doc), rest[size:]
	}
	return docs
}

// find returns the quotes a filter asks for, newest first.
func (f *fakeMongo) find(filter bson.M) bson.A {
	f.mu.Lock()
	defer f.mu.Unlock()
	found := bson.A{}
	for _, q := range slices.Backward(f.quotes) {
		if want, ok := filter["status"]; !ok || q["status"] == want {
			found = append(found, q)
		}
	}
	return found
}

// update applies a $set to the quote with that _id.
func (f *fakeMongo) update(docs []bson.M) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, d := range docs {
		for _, q := range f.quotes {
			if q["_id"] == d["q"].(bson.M)["_id"] {
				maps.Copy(q, d["u"].(bson.M)["$set"].(bson.M))
			}
		}
	}
}

// startFakeMongo serves a fakeMongo on addr until the test ends.
func startFakeMongo(t *testing.T, addr string) *fakeMongo {
	t.Helper()
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeMongo{addr: ln.Addr().String()}
	f.quotes = []bson.M{{"_id": primitive.NewObjectID(), "name": "Ann", "quote": "stub quote", "timestamp": time.Now()}}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(c)
		}
	}()
	return f
}

func (f *fakeMongo) serve(c net.Conn) {
	defer c.Close()
	for {
		head := make([]byte, 16)
		if _, err := io.ReadFull(c, head); err != nil {
			return
		}
		body := make([]byte, binary.LittleEndian.Uint32(head)-16)
		if _, err := io.ReadFull(c, body); err != nil {
			return
		}
		for f.hang.Load() {
			time.Sleep(10 * time.Millisecond)
		}

		reply := bson.D{{Key: "ok", Value: 1.0}, {Key: "isWritablePrimary", Value: true}, {Key: "ismaster", Value: true}, {Key: "minWireVersion", Value: 0}, {Key: "maxWireVersion", Value: 17}, {Key: "maxBsonObjectSize", Value: 16777216}, {Key: "maxMessageSizeBytes", Value: 48000000}, {Key: "maxWriteBatchSize", Value: 100000}}
		legacy := binary.LittleEndian.Uint32(head[12:]) == 2004 // OP_QUERY handshake
		if !legacy {
			var cmd bson.D
			if err := bson.Unmarshal(body[5:5+binary.LittleEndian.Uint32(body[5:])], &cmd); err != nil || len(cmd) == 0 {
				return
			}
			app := true
			counter := bson.D{{Key: "_id", Value: "x"}, {Key: "count", Value: 7}}
			switch cmd[0].Key {
			case "update", "insert":
				if docs := sent(body[5+binary.LittleEndian.Uint32(body[5:]):]); cmd[0].Value == "quotes" && cmd[0].Key == "insert" {
					f.mu.Lock()
					f.quotes = append(f.quotes, docs...)
					f.mu.Unlock()
				} else if cmd[0].Value == "quotes" {
					f.update(docs)
				}
				reply = bson.D{{Key: "ok", Value: 1.0}, {Key: "n", Value: 1}, {Key: "nModified", Value: 1}}
			case "findAndModify":
				reply = bson.D{{Key: "ok", Value: 1.0}, {Key: "value", Value: counter}}
			case "find":
				docs := bson.A{counter}
				if cmd[0].Value == "quotes" {
					var asked struct{ Filter bson.M }
					if err := bson.Unmarshal(body[5:], &asked); err != nil {
						return
					}
					docs = f.find(asked.Filter)
				}
				reply = bson.D{{Key: "ok", Value: 1.0}, {Key: "cursor", Value: bson.D{{Key: "id", Value: int64(0)}, {Key: "ns", Value: "personal_website.x"}, {Key: "firstBatch", Value: docs}}}}
			default:
				app = false
			}
			if app {
				f.ops.Add(1)
				time.Sleep(time.Duration(f.delay.Load()))
			}
		}

		doc, err := bson.Marshal(reply)
		if err != nil {
			return
		}
		size, op := 21, uint32(2013) // OP_MSG
		if legacy {
			size, op = 36, 1 // OP_REPLY
		}
		out := make([]byte, size, size+len(doc))
		binary.LittleEndian.PutUint32(out, uint32(size+len(doc)))
		copy(out[8:12], head[4:8])
		binary.LittleEndian.PutUint32(out[12:], op)
		if legacy {
			binary.LittleEndian.PutUint32(out[32:], 1)
		}
		if _, err := c.Write(append(out, doc...)); err != nil {
			return
		}
	}
}

// useMongo points the db global at addr for the length of the test.
func useMongo(t *testing.T, addr string, opts ...*options.ClientOptions) {
	t.Helper()
	opts = append([]*options.ClientOptions{options.Client().ApplyURI("mongodb://" + addr)}, opts...)
	c, err := mongo.Connect(context.Background(), opts...)
	if err != nil {
		t.Fatal(err)
	}
	db = c.Database("personal_website")
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		c.Disconnect(ctx)
	})
}

// refusedAddr returns a local address nothing is listening on.
func refusedAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().String()
}
