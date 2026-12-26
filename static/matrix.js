// The taste matrix. Point near a cover to see its title and scores. A click
// opens it on Loggit; on a touch screen the first tap shows it, the next opens it.
(() => {
    const plot = document.querySelector('.plot');
    if (!plot) return;
    const area = plot.querySelector('.points'), points = [...area.children];
    const card = document.createElement('a'), title = document.createElement('strong');
    const lines = ['corner', 'x', 'y'].map(() => document.createElement('span'));
    card.className = 'point-card';
    card.target = '_blank';
    card.rel = 'noopener';
    card.tabIndex = -1;
    card.append(title, ...lines);
    let on = null, touch = false;

    // The closest cover showing, if one is within reach.
    const near = e => {
        const box = area.getBoundingClientRect();
        let best = null, reach = 36;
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
        const { x, y } = p.dataset, right = x > 50, low = y < 50;
        title.textContent = p.dataset.title;
        lines[0].textContent = p.dataset.corner;
        lines[1].textContent = `Enjoyment ${x}`;
        lines[2].textContent = `Quality ${y}`;
        card.href = p.href;
        card.classList.toggle('tap', touch);
        // Beside the cover, on whichever side has the room.
        card.style.left = `${x}%`;
        card.style.top = `${100 - y}%`;
        card.style.translate = `${right ? 'calc(-100% - 1.25rem)' : '1.25rem'} ${low ? 'calc(-100% + 1rem)' : '-1rem'}`;
        area.append(card);
    };

    plot.addEventListener('pointerdown', e => { touch = e.pointerType !== 'mouse'; });
    plot.addEventListener('pointermove', e => {
        if (e.pointerType !== 'mouse') return;
        touch = false;
        show(near(e));
    });
    plot.addEventListener('pointerleave', e => { if (e.pointerType === 'mouse') show(null); });
    plot.addEventListener('click', e => {
        if (e.target.closest('.point-card')) return;
        e.preventDefault();
        const p = near(e);
        if (p && (p === on || !touch)) window.open(p.href, '_blank', 'noopener');
        else show(p);
    });
    document.addEventListener('pointerdown', e => { if (!plot.contains(e.target)) show(null); });
    document.querySelector('.kinds').addEventListener('change', () => show(null));
})();
