// The counter moves the moment it's pressed and saves behind the press. Quick
// presses go out together, so none are lost and none have to wait.
if (!window.counting) {
    window.counting = true;
    const mostAtOnce = 100; // the server takes no more in one go
    let saved = null;       // the newest numbers from the server: { count, clicks }
    let waiting = [], sending = []; // presses, each 1 or -1
    let connected = false;

    const show = () => {
        const el = document.getElementById('counter-value'), clicks = document.getElementById('total-clicks');
        if (!saved || !el || !clicks) return;
        const mine = [...sending, ...waiting];
        const put = (at, n) => { if (at.textContent !== String(n)) at.textContent = n; };
        const count = saved.count + mine.reduce((sum, step) => sum + step, 0);
        if (!(count === 42 && el.textContent === '101010')) put(el, count); // eggs.js is playing with it
        put(clicks, saved.clicks + mine.length);
    };

    // Every press adds a click, so more clicks means newer numbers.
    const newer = to => { if (to && (!saved || to.clicks >= saved.clicks)) saved = to; };

    // News that comes while a press is on its way may or may not include it, so
    // it waits for the answer.
    let news = null;
    const hear = to => {
        if (!sending.length) { newer(to); show(); }
        else if (!news || to.clicks >= news.clicks) news = to;
    };

    const save = async () => {
        if (sending.length || !waiting.length) return;
        sending = waiting.splice(0, mostAtOnce);
        let answer = null;
        try {
            const up = sending.filter(step => step > 0).length;
            const reply = await fetch('/count', {
                method: 'POST', keepalive: true, // it still goes out if they leave
                body: new URLSearchParams({ up, down: sending.length - up }),
            });
            if (reply.ok) answer = await reply.json();
        } catch { /* the number goes back below */ }
        sending = [];
        if (answer) newer({ count: answer.count, clicks: answer.totalClicks });
        newer(news);
        news = null;
        show();
        save();
    };

    addEventListener('click', e => {
        const button = e.target.closest?.('[data-step]');
        if (!button) return;
        waiting.push(+button.dataset.step);
        show();
        save();
    });

    // Everyone with the page open sees everyone's presses.
    const connect = () => {
        connected = true;
        const ws = new WebSocket((location.protocol === 'https:' ? 'wss:' : 'ws:') + '//' + location.host + '/ws');
        ws.onmessage = e => {
            const to = JSON.parse(e.data);
            hear({ count: to.count, clicks: to.totalClicks });
        };
        ws.onclose = () => setTimeout(connect, 2000);
    };

    // The page brings its own numbers when it loads, late or by Back.
    let known = null;
    const setUp = () => {
        const el = document.getElementById('counter-value');
        if (!el || el === known) return;
        known = el;
        if (el.dataset.count) hear({ count: +el.dataset.count, clicks: +el.dataset.clicks });
        show();
        if (!connected) connect();
    };
    if (document.readyState === 'loading') addEventListener('DOMContentLoaded', setUp); else setUp();
    for (const swap of ['htmx:afterSettle', 'htmx:oobAfterSwap', 'htmx:historyRestore']) addEventListener(swap, setUp);
}
