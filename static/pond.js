// Fishing on the page for bad links. Tap the water to cast there, or use the
// button. The fly lands, floats a while, and comes back with nothing.
(() => {
    const pond = document.querySelector('.pond');
    if (!pond) return;
    const canvas = pond.querySelector('canvas'), button = pond.querySelector('button'), status = pond.querySelector('[role="status"]');
    const ctx = canvas.getContext('2d');
    const still = matchMedia('(prefers-reduced-motion: reduce)');
    const results = ['Nothing.', 'Still nothing.', 'A leaf.', 'Weeds.', 'A nibble. No, another leaf.', 'Nothing biting here.'];
    let w, h, casts = 0, cast = null, rings = [], frame = 0;

    const size = () => {
        const dpr = Math.min(devicePixelRatio || 1, 2);
        w = canvas.clientWidth; h = canvas.clientHeight;
        canvas.width = w * dpr; canvas.height = h * dpr;
        ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
        draw(performance.now());
    };
    const mix = (a, b, t) => a + (b - a) * t;
    const ease = t => t * t * (3 - 2 * t);

    // The rod leans back, whips forward, and settles. 0 is at rest.
    const lean = t => t < .45 ? -ease(t / .45) : t < .75 ? mix(-1, .35, ease((t - .45) / .3)) : t < 1.2 ? mix(.35, 0, ease((t - .75) / .45)) : 0;

    function draw(now) {
        ctx.clearRect(0, 0, w, h);
        rings = rings.filter(r => now - r.at < 2200);
        for (const r of rings) {
            const t = (now - r.at) / 2200;
            ctx.strokeStyle = `rgb(225 232 222 / ${.5 * (1 - t)})`;
            ctx.lineWidth = 1.5;
            for (const k of [1, .55]) { ctx.beginPath(); ctx.ellipse(r.x, r.y, 4 + 46 * t * k, 1.5 + 15 * t * k, 0, 0, 7); ctx.stroke(); }
        }
        const t = cast ? (now - cast.at) / 1000 : 9, a = -.62 + (still.matches ? 0 : lean(t)) * -.55 * -1;
        const reach = Math.min(h * .95, w * .62), bx = w * .96, by = h * 1.04;
        const tx = bx + Math.sin(a) * reach, ty = by - Math.cos(a) * reach * .9;
        // rod
        const mx = mix(bx, tx, .5) + 6, my = mix(by, ty, .5) - 8;
        ctx.lineCap = 'round';
        for (const [from, to, thick, color] of [[0, .28, 7, '#6d4a2c'], [.2, .62, 4, '#8a6036'], [.55, 1, 2, '#a97b4a']]) {
            ctx.beginPath(); ctx.lineWidth = thick; ctx.strokeStyle = color;
            for (let i = 0; i <= 12; i++) {
                const u = mix(from, to, i / 12), v = 1 - u;
                ctx.lineTo(v * v * bx + 2 * u * v * mx + u * u * tx, v * v * by + 2 * u * v * my + u * u * ty);
            }
            ctx.stroke();
        }
        // line and fly
        let fx = tx - 4, fy = ty + h * .16, sag = 0;
        if (cast) {
            const u = still.matches ? 1 : Math.min(1, Math.max(0, (t - .5) / .75)), k = ease(u);
            const away = cast.done ? Math.min(1, (now - cast.done) / 500) : 0;
            fx = mix(mix(tx, cast.x, k), tx - 4, away);
            fy = mix(mix(ty, cast.y, k) - Math.sin(k * Math.PI) * h * .3, ty + h * .16, away);
            if (u === 1 && !away) fy += Math.sin(now / 420) * 1.6;
            sag = (u === 1 ? h * .1 : 0) * (1 - away);
        }
        ctx.beginPath(); ctx.lineWidth = 1.2; ctx.strokeStyle = 'rgb(240 236 225 / .8)';
        ctx.moveTo(tx, ty); ctx.quadraticCurveTo(mix(tx, fx, .5), mix(ty, fy, .5) + sag, fx, fy); ctx.stroke();
        ctx.fillStyle = '#f6ab8b'; ctx.beginPath(); ctx.ellipse(fx, fy, 5, 3.2, 0, 0, 7); ctx.fill();
        ctx.strokeStyle = '#f1ece6'; ctx.lineWidth = 1.4; ctx.beginPath(); ctx.moveTo(fx, fy); ctx.lineTo(fx + 5, fy - 6); ctx.moveTo(fx, fy); ctx.lineTo(fx - 3, fy - 7); ctx.stroke();
    }

    const tick = now => {
        frame = 0;
        if (!canvas.isConnected) return;
        const t = (now - cast.at) / 1000;
        if (!cast.landed && t > 1.25) { cast.landed = true; rings.push({ x: cast.x, y: cast.y, at: now }); }
        if (!cast.done && t > cast.wait) {
            cast.done = now;
            rings.push({ x: cast.x, y: cast.y, at: now });
            tell();
        }
        draw(now);
        if (!cast.done || now - cast.done < 2300) frame = requestAnimationFrame(tick);
    };
    const tell = () => {
        casts++;
        if (casts % 7 === 0) {
            const home = Object.assign(document.createElement('a'), { href: '/', textContent: 'the home page' });
            status.replaceChildren('Something at last: ', home, '.');
        } else status.textContent = results[(casts - 1) % 7];
        button.textContent = 'Cast again';
    };
    const throwLine = (x, y) => {
        if (cast && !cast.done) return;
        status.textContent = '';
        cast = { x, y, at: performance.now(), wait: 2.8 + Math.random() * 1.8 };
        if (still.matches) {
            draw(cast.at);
            setTimeout(() => { if (canvas.isConnected) { cast.done = performance.now(); tell(); } }, 1500);
            return;
        }
        if (!frame) frame = requestAnimationFrame(tick);
    };
    canvas.addEventListener('click', e => {
        const box = canvas.getBoundingClientRect();
        throwLine(e.clientX - box.left, Math.max(h * .3, e.clientY - box.top));
    });
    button.addEventListener('click', () => throwLine(w * (.12 + Math.random() * .4), h * (.4 + Math.random() * .25)));
    button.hidden = false;
    new ResizeObserver(size).observe(canvas);
})();
