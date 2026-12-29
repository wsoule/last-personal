// Small surprises, for whoever pokes at things. None of them loads a picture
// until it is found, and each works by touch, mouse and keyboard.
(() => {
    if (window.eggs) return;
    window.eggs = true;

    const art = document.currentScript.dataset;
    const still = matchMedia('(prefers-reduced-motion: reduce)');
    const make = (tag, props, ...inside) => {
        const el = Object.assign(document.createElement(tag), props);
        el.append(...inside);
        return el;
    };
    const plural = (n, one, many) => `${n.toLocaleString('en-US')} ${n === 1 ? one : many}`;

    // Add one to a count every visitor shares. Resolves to the total, or null.
    const tally = path => fetch(path, { method: 'POST' })
        .then(r => r.ok ? r.json() : null).then(d => d && d.count).catch(() => null);

    // A card at the foot of the screen that leaves on its own.
    const note = make('div', { className: 'note' });
    note.setAttribute('role', 'status');
    let noteTimer;
    const say = (...inside) => {
        if (graves) return;
        if (!note.isConnected) document.body.append(note);
        note.replaceChildren(...inside);
        note.style.animation = 'none';
        note.offsetWidth; // start the entrance over
        note.style.animation = '';
        clearTimeout(noteTimer);
        noteTimer = setTimeout(() => note.replaceChildren(), 5500);
    };

    /* 1. Catch the trout: three quick taps on the scroll bar's fish. */
    const kinds = [['brook trout', 6, 15], ['brown', 8, 24], ['brown', 8, 24], ['rainbow', 8, 22]];
    let lastCatch = -Infinity;
    const catchTrout = async () => {
        if (performance.now() - lastCatch < 2500) return;
        lastCatch = performance.now();
        const [kind, least, most] = kinds[Math.floor(Math.random() * kinds.length)];
        const inches = Math.round(least + (most - least) * (Math.random() + Math.random()) / 2);
        if (window.troutBar.hook) window.troutBar.hook();
        const total = tally('/trout');
        await new Promise(done => setTimeout(done, still.matches ? 0 : 900));
        const small = make('small');
        say(make('img', { src: art.trout, alt: '', width: 60 + inches * 7 }), make('strong', {}, `${inches} inch ${kind}, released`), small);
        const n = await total;
        if (n) small.textContent = `${plural(n, 'trout', 'trout')} caught here so far`;
    };

    /* 2. The startup graveyard, under "They both died". */
    let graves = null, cameFrom = null;
    const closeGraves = () => {
        if (!graves) return;
        const inside = graves.contains(document.activeElement);
        graves.remove();
        graves = null;
        if (inside && cameFrom && cameFrom.isConnected) cameFrom.focus({ preventScroll: true });
    };
    const payRespects = async () => {
        const here = graves;
        if (!still.matches) {
            const f = make('span', { className: 'paid', textContent: 'F' });
            f.style.marginLeft = (Math.random() * 8 - 4) + 'rem';
            f.onanimationend = () => f.remove();
            here.append(f);
        }
        const n = await tally('/respects');
        if (n) here.querySelector('.soft').textContent = `${plural(n, 'respect', 'respects')} paid`;
    };
    const openGraves = from => {
        if (graves) return;
        note.replaceChildren();
        cameFrom = from;
        const stones = make('div', { className: 'stones' }, make('p', {}, 'Hydrogen'), make('p', {}, 'Brass Raven'));
        for (const stone of stones.children) stone.style.backgroundImage = `url(${art.stone})`;
        const turf = make('div', { className: 'turf' });
        turf.style.backgroundImage = `url(${art.sage})`;
        const touch = matchMedia('(pointer: coarse)').matches;
        const pay = make('button', { type: 'button', textContent: touch ? 'Pay respects' : 'Press F to pay respects', onclick: payRespects });
        const leave = make('button', { type: 'button', className: 'btn-link', textContent: 'Leave', onclick: closeGraves });
        const count = make('p', { className: 'soft' });
        count.setAttribute('role', 'status');
        graves = make('div', { className: 'graves' }, stones, turf, make('strong', {}, 'They both died'), make('div', { className: 'graves-row' }, pay, leave, count));
        graves.setAttribute('role', 'dialog');
        graves.setAttribute('aria-label', 'Startup graveyard');
        document.body.append(graves);
        pay.focus({ preventScroll: true });
    };

    /* 3. The barn's light. */
    const barnLight = button => {
        const on = button.getAttribute('aria-pressed') !== 'true';
        button.style.setProperty('--lit', `url(${button.dataset.lit})`);
        button.setAttribute('aria-pressed', on);
    };

    /* 4. The loose mule. The sheet holds the body, then its four legs, each on
       the same small frame with the point it swings from. */
    const frameW = 393, frameH = 508;
    const legs = [[2, 141, 315, 0], [4, 300, 302, 1.75], [1, 69, 311, 3.14], [3, 216, 307, 4.9]];
    let muleOut = false;
    const looseMule = () => {
        if (muleOut) return;
        muleOut = true;
        const canvas = make('canvas', { className: 'mule' }), ctx = canvas.getContext('2d'), sheet = new Image();
        canvas.setAttribute('aria-hidden', 'true');
        const done = () => { canvas.remove(); muleOut = false; };
        sheet.onerror = done;
        sheet.onload = () => {
            document.body.append(canvas);
            const w = canvas.clientWidth, scale = w * Math.min(devicePixelRatio || 1, 2) / frameW;
            canvas.width = frameW * scale;
            canvas.height = (frameH + 14) * scale;
            const draw = (step, swing) => {
                const bob = swing * 5 * Math.abs(Math.sin(step));
                ctx.setTransform(scale, 0, 0, scale, 0, 0);
                ctx.clearRect(0, 0, frameW, frameH + 14);
                for (const [tile, x, y, phase] of legs) {
                    ctx.setTransform(scale, 0, 0, scale, 0, 0);
                    ctx.translate(x, y + 9 - bob);
                    ctx.rotate(swing * .24 * Math.sin(step + phase));
                    ctx.drawImage(sheet, tile * frameW, 0, frameW, frameH, -x, -y, frameW, frameH);
                }
                ctx.setTransform(scale, 0, 0, scale, 0, 0);
                ctx.translate(frameW * .4, frameH * .5 + 9 - bob);
                ctx.rotate(swing * .018 * Math.sin(step * 2));
                ctx.drawImage(sheet, 0, 0, frameW, frameH, -frameW * .4, -frameH * .5, frameW, frameH);
            };
            say(make('strong', {}, 'There goes a mule'));
            if (still.matches) {
                draw(0, 0);
                canvas.style.left = `calc(50% - ${w / 2}px)`;
                canvas.style.bottom = '7rem';
                setTimeout(done, 5000);
                return;
            }
            const start = performance.now(), pace = w * .62; // screen pixels a second
            const walk = now => {
                const t = Math.max(0, now - start) / 1000, x = t * pace - w;
                if (x > innerWidth || !canvas.isConnected) return done();
                canvas.style.transform = `translateX(${x}px)`;
                draw(t * 5.2, 1);
                requestAnimationFrame(walk);
            };
            requestAnimationFrame(walk);
        };
        sheet.src = art.mule;
    };

    // Whether a point on the screen is over the rider in the top painting,
    // however the painting is cropped.
    const onCowboy = (x, y) => {
        const cover = document.querySelector('.cover');
        if (!cover) return false;
        const box = cover.getBoundingClientRect(), w = 2400, h = 1626;
        const scale = Math.max(box.width / w, box.height / h);
        const [px, py] = getComputedStyle(cover).objectPosition.split(' ').map(v => parseFloat(v) / 100);
        const ix = (x - box.left - (box.width - w * scale) * px) / scale, iy = (y - box.top - (box.height - h * scale) * py) / scale;
        return y > box.top && y < box.bottom && ix > 1390 && ix < 1850 && iy > 320 && iy < 1080;
    };

    /* 6. Counter secrets. */
    const trouts = () => {
        for (let i = 0; i < 14; i++) {
            const size = 90 + Math.random() * 90, side = Math.random() < .5 ? 1 : -1;
            const fish = make('img', { className: 'leaper', src: art.trout, alt: '', width: size });
            const x = Math.random() * (innerWidth - size), up = innerHeight * (.35 + Math.random() * .45), over = side * innerWidth * .18;
            Object.assign(fish.style, { position: 'fixed', left: x + 'px', top: '100%' });
            document.body.append(fish);
            fish.animate([
                { transform: `translate(0, 0) scaleX(${side}) rotate(-60deg)`, easing: 'cubic-bezier(.2,.6,.5,1)' },
                { transform: `translate(${over / 2}px, ${-up}px) scaleX(${side}) rotate(0deg)`, easing: 'cubic-bezier(.5,0,.8,.4)' },
                { transform: `translate(${over}px, 0) scaleX(${side}) rotate(60deg)` },
            ], { duration: 1500 + Math.random() * 700, delay: i * 130, fill: 'both' }).onfinish = () => fish.remove();
        }
    };
    const secrets = {
        42: () => say(make('strong', {}, '42'), make('small', {}, 'Still looking for the question')),
        69: () => say(make('strong', {}, 'Nice')),
        1000: () => {
            if (!still.matches) trouts();
            say(make('strong', {}, 'One thousand'), make('small', {}, 'The trout are impressed'));
        },
    };
    // What the number itself does. A click updates it twice, once from the
    // click and once from the live feed, so this can run again on a new element.
    const dress = {
        42: el => { el.textContent = '101010'; },
        69: el => { // it reads the same upside down
            if (!still.matches) el.animate([{}, { transform: 'rotate(180deg)', offset: .35 }, { transform: 'rotate(180deg)', offset: .6 }, {}], { duration: 2400, easing: 'ease-in-out' });
        },
    };
    let counted = null, dressed = 0;
    const readCounter = () => {
        const el = document.getElementById('counter-value');
        if (!el || el.textContent === '101010') return;
        const n = el.textContent.trim();
        if (!n) return; // still on its way
        if (n !== counted) {
            const first = counted === null, box = el.getBoundingClientRect();
            counted = n;
            clearTimeout(dressed);
            dressed = 0;
            if (first || !secrets[n] || box.bottom < 0 || box.top > innerHeight) return;
            secrets[n]();
            if (dress[n]) dressed = setTimeout(() => {
                dressed = 0;
                const now = document.getElementById('counter-value');
                if (now && now.textContent === '101010') now.textContent = '42';
            }, n === '42' ? 4000 : 300);
        }
        if (dressed) dress[n](el);
    };
    const counterWatch = new MutationObserver(readCounter);

    // Each page gets set up when it arrives, whether loaded or swapped in.
    const setUp = () => {
        closeGraves();
        for (const el of document.querySelectorAll('.died')) {
            el.tabIndex = 0;
            el.setAttribute('role', 'button');
        }
        counterWatch.disconnect();
        clearTimeout(dressed);
        dressed = 0;
        counted = null;
        const counter = document.getElementById('counter-section');
        if (counter) counterWatch.observe(counter, { childList: true, characterData: true, subtree: true });
        readCounter();
    };
    addEventListener('DOMContentLoaded', setUp);
    addEventListener('htmx:afterSettle', e => { if (e.target === document.body || e.detail.boosted) setUp(); });
    addEventListener('htmx:historyRestore', setUp);

    // Taps. A tap is short and stays put, so scrolling and dragging never count.
    const controls = 'a, button, input, select, textarea, label, summary, [role="button"]';
    let down = null, fishTaps = [], cowboyTaps = [];
    const quick = (taps, count, within) => {
        const now = performance.now();
        taps.push(now);
        while (now - taps[0] > within) taps.shift();
        return taps.length >= count && taps.splice(0).length > 0;
    };
    addEventListener('pointerdown', e => { down = e.isPrimary && !e.button ? { x: e.clientX, y: e.clientY, t: e.timeStamp } : null; }, true);
    addEventListener('pointercancel', () => { down = null; }, true);
    addEventListener('pointerup', e => {
        if (!down || Math.hypot(e.clientX - down.x, e.clientY - down.y) > 8 || e.timeStamp - down.t > 400) return;
        const { x, y } = down;
        down = null;
        if (graves && !graves.contains(e.target)) return closeGraves();
        const bar = window.troutBar || {};
        if (bar.at && bar.at(x, y, e.pointerType === 'mouse' ? 2 : 14)) {
            if (e.target.closest(controls)) return;
            if (quick(fishTaps, 3, 1400)) catchTrout(); else bar.startle();
        } else if (e.target.closest('.hero') && !e.target.closest(controls) && onCowboy(x, y) && quick(cowboyTaps, 5, 3000)) looseMule();
    }, true);
    // Quick clicks on the cowboy shouldn't select the words above him.
    addEventListener('mousedown', e => { if (e.detail > 1 && e.target.closest('.hero') && onCowboy(e.clientX, e.clientY)) e.preventDefault(); });

    addEventListener('click', e => {
        const died = e.target.closest('.died'), barn = e.target.closest('.barn-light');
        if (died) openGraves(died);
        if (barn) barnLight(barn);
    });

    // Keys. Words typed at the page itself, never in a field.
    let typed = '';
    addEventListener('keydown', e => {
        if (e.ctrlKey || e.metaKey || e.altKey || e.isComposing) return;
        if (e.target.closest && e.target.closest('input, textarea, select, [contenteditable]')) return;
        if (graves) {
            if (e.key === 'Escape') return closeGraves();
            if (e.key.toLowerCase() === 'f' && !e.repeat) return void payRespects();
        }
        if ((e.key === 'Enter' || e.key === ' ') && e.target.classList && e.target.classList.contains('died')) {
            e.preventDefault();
            return openGraves(e.target);
        }
        if (e.key.length !== 1 || e.repeat) return;
        typed = (typed + e.key.toLowerCase()).slice(-6);
        if (typed.endsWith('yeehaw')) looseMule();
        if (typed.endsWith('trout')) catchTrout();
    });
})();
