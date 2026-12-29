// The taste matrix. Point near a cover to see its title and scores. A click
// opens it on Loggit; on a touch screen the first tap shows it, the next opens it.
// Pinch, Ctrl and scroll, the buttons or the keyboard zoom in. A plain scroll
// or swipe always belongs to the page until someone has zoomed.
(() => {
    const plot = document.querySelector('.plot');
    if (!plot) return;
    const area = plot.querySelector('.points'), points = [...area.children];
    const most = 8;
    let zoom = 1;

    /* The title card */
    const card = document.createElement('a'), title = document.createElement('strong');
    const lines = ['corner', 'x', 'y'].map(() => document.createElement('span'));
    card.target = '_blank';
    card.rel = 'noopener';
    card.tabIndex = -1;
    card.append(title, ...lines);
    let on = null, touch = false;

    // The closest cover showing, if one is within reach.
    const near = e => {
        const box = area.getBoundingClientRect();
        let best = null, reach = Math.max(36, points[0].offsetWidth * .8);
        for (const p of points) {
            if (!p.offsetParent) continue; // filtered out
            const far = Math.hypot(e.clientX - box.left - box.width * p.dataset.x / 100, e.clientY - box.bottom + box.height * p.dataset.y / 100);
            if (far < reach) [best, reach] = [p, far];
        }
        return best;
    };

    const show = p => {
        if (p === on) return;
        on?.classList.remove('on');
        on = p;
        if (!p) return card.remove();
        p.classList.add('on');
        const { x, y } = p.dataset, seen = plot.getBoundingClientRect(), all = area.getBoundingClientRect();
        title.textContent = p.dataset.title;
        lines[0].textContent = p.dataset.corner;
        lines[1].textContent = `Enjoyment ${x}`;
        lines[2].textContent = `Quality ${y}`;
        card.href = p.href;
        // Beside the cover, on whichever side of what's showing has the room.
        const across = all.left + all.width * x / 100 - seen.left, down = all.bottom - all.height * y / 100 - seen.top;
        card.className = `point-card ${across > seen.width / 2 ? 'left' : 'right'}${down > seen.height / 2 ? ' low' : ''}${touch ? ' tap' : ''}`;
        card.style.left = `${x}%`;
        card.style.top = `${100 - y}%`;
        card.style.marginTop = 0;
        area.append(card);
        // A long title can make it taller than the room it has, so nudge it back in.
        const sits = card.getBoundingClientRect();
        card.style.marginTop = `${Math.max(0, seen.top + 4 - sits.top) || Math.min(0, seen.bottom - 4 - sits.bottom)}px`;
    };

    /* Zoom. A spot is a place on the matrix, 0 to 1 each way, so it stays under
       the fingers or the mouse however far in the view goes. */
    const bar = document.querySelector('.zoom'), button = Object.fromEntries([...bar.querySelectorAll('button')].map(b => [b.dataset.zoom, b]));
    const spotAt = (x, y) => {
        const box = area.getBoundingClientRect();
        return [(x - box.left) / box.width, (y - box.top) / box.height];
    };
    let sharpen = 0;
    const setZoom = (to, spot, x, y) => {
        zoom = Math.min(most, Math.max(1, to));
        if (zoom < 1.02) zoom = 1;
        show(null);
        plot.style.setProperty('--z', zoom);
        plot.style.setProperty('--grow', zoom ** .6);
        plot.classList.toggle('zoomed', zoom > 1);
        const box = area.getBoundingClientRect();
        plot.scrollLeft += box.left + box.width * spot[0] - x;
        plot.scrollTop += box.top + box.height * spot[1] - y;

        const held = document.activeElement;
        button.in.disabled = zoom === most;
        button.out.disabled = button.all.disabled = zoom === 1;
        if (held.disabled) plot.focus({ preventScroll: true });
        clearTimeout(sharpen); // bigger covers get sharper pictures, once it settles
        sharpen = setTimeout(() => {
            const wide = `${Math.max(30, points[0].offsetWidth)}px`;
            for (const img of area.querySelectorAll('img[srcset]')) img.sizes = wide;
        }, 200);
    };

    // Buttons and keys glide around the middle of what's showing. Quick presses
    // add up: each one counts from where the last was heading.
    let glide = 0, heading = 0;
    const stop = () => { cancelAnimationFrame(glide); heading = 0; };
    const glideTo = to => {
        stop();
        const middle = () => { const box = plot.getBoundingClientRect(); return [box.left + box.width / 2, box.top + box.height / 2]; };
        const from = zoom, spot = spotAt(...middle()), start = performance.now();
        const long = matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : 220;
        heading = to = Math.min(most, Math.max(1, to));
        const step = now => {
            const t = long ? Math.min(1, Math.max(0, now - start) / long) : 1;
            setZoom(from * (to / from) ** (1 - (1 - t) ** 3), spot, ...middle());
            if (t < 1) glide = requestAnimationFrame(step);
            else heading = 0;
        };
        step(start);
    };
    const does = { in: () => glideTo((heading || zoom) * 2), out: () => glideTo((heading || zoom) / 2), all: () => glideTo(1) };
    for (const name in does) button[name].addEventListener('click', does[name]);
    const keys = { '+': 'in', '=': 'in', '-': 'out', _: 'out', 0: 'all', Escape: 'all' };
    plot.addEventListener('keydown', e => {
        if (e.ctrlKey || e.metaKey || e.altKey || !keys[e.key]) return;
        e.preventDefault();
        does[keys[e.key]]();
    });

    // Two fingers.
    let pinch = null;
    const fingers = e => {
        const [a, b] = e.touches;
        return { x: (a.clientX + b.clientX) / 2, y: (a.clientY + b.clientY) / 2, apart: Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY) || 1 };
    };
    plot.addEventListener('touchstart', e => {
        if (e.targetTouches.length !== 2) return;
        if (e.cancelable) e.preventDefault();
        stop();
        const at = fingers(e);
        pinch = { spot: spotAt(at.x, at.y), zoom, apart: at.apart };
    }, { passive: false });
    plot.addEventListener('touchmove', e => {
        if (!pinch || e.touches.length < 2) return;
        if (e.cancelable) e.preventDefault();
        const at = fingers(e);
        setZoom(pinch.zoom * at.apart / pinch.apart, pinch.spot, at.x, at.y);
    }, { passive: false });
    for (const end of ['touchend', 'touchcancel']) plot.addEventListener(end, e => { if (e.touches.length < 2) pinch = null; });

    // A trackpad pinch arrives as Ctrl and scroll, except in Safari, which has
    // its own events and also sends them for fingers.
    plot.addEventListener('wheel', e => {
        if (!e.ctrlKey && !e.metaKey) return;
        e.preventDefault();
        stop();
        const turn = Math.min(50, Math.max(-50, e.deltaMode ? e.deltaY * 20 : e.deltaY));
        setZoom(zoom * Math.exp(-turn / 100), spotAt(e.clientX, e.clientY), e.clientX, e.clientY);
    }, { passive: false });
    let squeeze = null;
    plot.addEventListener('gesturestart', e => { e.preventDefault(); squeeze = { spot: spotAt(e.clientX, e.clientY), zoom }; });
    plot.addEventListener('gesturechange', e => {
        e.preventDefault();
        if (!pinch && squeeze) setZoom(squeeze.zoom * e.scale, squeeze.spot, e.clientX, e.clientY);
    });

    /* Pointing, tapping, and dragging with a mouse. Fingers drag by scrolling. */
    let drag = null, dragged = false;
    plot.addEventListener('pointerdown', e => {
        touch = e.pointerType !== 'mouse';
        dragged = false;
        if (!touch && !e.button && zoom > 1) drag = { x: e.clientX, y: e.clientY, left: plot.scrollLeft, top: plot.scrollTop };
    });
    plot.addEventListener('pointermove', e => {
        if (e.pointerType !== 'mouse') return;
        touch = false;
        if (!drag) return show(near(e));
        const x = e.clientX - drag.x, y = e.clientY - drag.y;
        if (!dragged) {
            if (Math.hypot(x, y) < 5) return;
            dragged = true;
            show(null);
            plot.classList.add('dragging');
            plot.setPointerCapture(e.pointerId);
        }
        plot.scrollTo(drag.left - x, drag.top - y);
    });
    for (const end of ['pointerup', 'pointercancel']) plot.addEventListener(end, () => { drag = null; plot.classList.remove('dragging'); });
    plot.addEventListener('dragstart', e => e.preventDefault());
    plot.addEventListener('pointerleave', e => { if (e.pointerType === 'mouse') show(null); });
    plot.addEventListener('click', e => {
        if (e.target.closest('.point-card')) return;
        e.preventDefault();
        if (dragged) return;
        const p = near(e);
        if (p && (p === on || !touch)) window.open(p.href, '_blank', 'noopener');
        else show(p);
    });
    document.addEventListener('pointerdown', e => { if (!plot.contains(e.target)) show(null); });
    document.querySelector('.kinds').addEventListener('change', () => show(null));

    const mac = /Mac/.test(navigator.platform);
    bar.querySelector('.soft').textContent = matchMedia('(pointer: coarse)').matches ? 'Pinch to zoom, drag to look around' : `${mac ? '⌘' : 'Ctrl'} and scroll to zoom, drag to look around`;
    bar.hidden = false;
    button.out.disabled = button.all.disabled = true;
})();
