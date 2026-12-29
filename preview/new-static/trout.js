// The scroll bar is a trout. It swims to wherever you are on the page, tail
// beating while it moves, and holds still once it gets there. The page itself
// still scrolls the normal way; only the bar's looks change. Without this
// script, the browser's own scroll bar stays.
(() => {
    if (window.troutBar || matchMedia('(forced-colors: active)').matches) return;
    window.troutBar = {};

    const root = document.documentElement;
    const still = matchMedia('(prefers-reduced-motion: reduce)');
    const rail = document.createElement('div');
    const canvas = document.createElement('canvas');
    const ctx = canvas.getContext('2d');
    const fish = new Image();
    rail.className = 'trout-rail';
    rail.setAttribute('aria-hidden', 'true');
    rail.append(canvas);

    let width, length, thick, travel, range, dpr; // sizes
    let y = 0, facing = 1, beat = 0, power = 0;   // the fish: place, way it points, stroke, effort
    let last = 0, frame = 0;
    let line = null;                              // the fishing line, while it is on one

    const measure = () => {
        range = root.scrollHeight - innerHeight;
        rail.hidden = range < 40;
        if (rail.hidden) return;
        width = rail.clientWidth;
        thick = width * .82;
        length = thick * fish.naturalWidth / fish.naturalHeight;
        travel = rail.clientHeight - length;
        dpr = Math.min(devicePixelRatio || 1, 3);
        // Setting a size wipes the canvas, so only when it changes: a phone's
        // address bar fires resize over and over while the page scrolls.
        const w = Math.round(width * dpr), h = Math.round(length * dpr);
        if (canvas.width !== w || canvas.height !== h) [canvas.width, canvas.height] = [w, h];
        canvas.style.height = length + 'px';
    };
    const goal = () => line ? line.y : Math.min(1, Math.max(0, scrollY / range)) * travel;

    // Draw the painting in thin slices from tail to nose. Each slice slides
    // sideways on a wave that starts small at the head and grows to the tail.
    const draw = () => {
        const slices = 48, step = fish.naturalWidth / slices, across = length / slices;
        const sway = s => power * width * (.02 + .16 * (1 - s) ** 1.5) * Math.sin(beat + s * 5.2);
        ctx.setTransform(1, 0, 0, 1, 0, 0);
        ctx.clearRect(0, 0, canvas.width, canvas.height);
        for (let i = 0; i < slices; i++) {
            const here = sway(i / slices), next = sway((i + 1) / slices);
            // The painting's length runs down the canvas, its back to the right.
            const along = facing * across, start = length / 2 + (i - slices / 2) * along;
            ctx.setTransform(dpr * (here - next) / -across, dpr * facing, -dpr, 0, dpr * (width / 2 + here), dpr * start);
            ctx.drawImage(fish, i * step, 0, step, fish.naturalHeight, 0, -thick / 2, across + .35, thick);
        }
        canvas.style.transform = `translateY(${y}px)`;
    };

    const swim = now => {
        const dt = Math.min(.05, (now - last) / 1000 || .016);
        last = now;
        const gap = goal() - y;
        y += gap * (1 - Math.exp(-dt * 7));
        const way = line ? -1 : Math.abs(gap) > 2 ? Math.sign(gap) : Math.sign(facing) || 1;
        facing += (way - facing) * (1 - Math.exp(-dt * 11));
        const effort = line ? 1 : Math.min(1, Math.abs(gap) / 24);
        power += (Math.max(effort, 0) - power) * (1 - Math.exp(-dt * (effort > power ? 10 : 1.4)));
        beat += dt * (5 + 9 * power);
        draw();
        if (line) line.style.height = y + length * .04 + 'px';
        const resting = power < .02 && Math.abs(gap) < .3 && 1 - Math.abs(facing) < .01;
        if (resting) { power = 0; facing = way; y = goal(); draw(); }
        frame = resting ? 0 : requestAnimationFrame(swim);
    };
    const wake = () => {
        if (rail.hidden || !fish.naturalWidth) return;
        if (still.matches) { power = 0; facing = 1; y = goal(); draw(); return; }
        if (!frame) { last = performance.now(); frame = requestAnimationFrame(swim); }
    };
    const resize = () => { measure(); wake(); };

    // A mouse can drag the fish, or press the water to send it there.
    let grab = null;
    const scrollToFish = e => scrollTo({ top: (e.clientY - grab) / travel * range, behavior: 'instant' });
    rail.addEventListener('pointerdown', e => {
        if (e.button || line) return;
        const onFish = e.clientY > y && e.clientY < y + length;
        grab = onFish ? e.clientY - goal() : length / 2;
        rail.setPointerCapture(e.pointerId);
        scrollToFish(e);
        e.preventDefault();
    });
    rail.addEventListener('pointermove', e => { if (grab !== null) scrollToFish(e); });
    for (const end of ['pointerup', 'pointercancel']) rail.addEventListener(end, () => { grab = null; });

    // For eggs.js: whether a point is on the fish, a start when it is touched,
    // and a fight at the end of a line when it is caught.
    window.troutBar.at = (x, py, reach) => !rail.hidden && !line && x > innerWidth - width - reach && py > y - reach && py < y + length + reach;
    window.troutBar.startle = () => { if (!still.matches) { power = 1; wake(); } };
    window.troutBar.hook = () => {
        if (rail.hidden || line || still.matches) return;
        const pulled = Math.min(travel, goal() * .5 + innerHeight * .12);
        line = document.createElement('div');
        line.className = 'trout-line';
        line.y = pulled;
        rail.append(line);
        wake();
        setTimeout(() => { line.remove(); line = null; wake(); }, 1900);
    };

    fish.onload = () => {
        root.classList.add('has-trout');
        root.append(rail); // beside the body, so moving between pages keeps it
        measure();
        if (rail.hidden) return;
        y = goal();
        if (!still.matches) power = 1; // a few strokes to say hello
        wake();
    };
    fish.src = document.currentScript.dataset.fish;

    addEventListener('scroll', wake, { passive: true });
    addEventListener('resize', resize);
    still.addEventListener('change', wake);
    const watch = new ResizeObserver(resize);
    const follow = () => { watch.disconnect(); watch.observe(document.body); };
    addEventListener('DOMContentLoaded', follow);
    addEventListener('htmx:afterSettle', follow);
})();
