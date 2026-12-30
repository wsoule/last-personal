// Preview only, never part of the site.
(() => {
    const root = document.documentElement;
    let other = false;
    try { other = sessionStorage.font === 'b'; } catch {}

    // The button that switches between the two fonts.
    const dress = b => {
        root.style.setProperty('--text', other ? '"Hanken Grotesk", sans-serif' : '"Libre Franklin", sans-serif');
        b.textContent = other ? 'Font B' : 'Font A';
        try { sessionStorage.font = other ? 'b' : 'a'; } catch {}
    };
    const setUp = () => {
        const b = document.createElement('button');
        b.style.cssText = 'position:fixed;z-index:9;left:12px;bottom:12px;min-height:44px;padding:0 14px;font:600 14px sans-serif;color:#fff;background:#211d1a;border-radius:22px;box-shadow:0 2px 10px #0004';
        b.onclick = () => { other = !other; dress(b); };
        document.body.append(b);
        dress(b);

        // There is no server here, so the counter and quotes stay on this page.
        document.querySelectorAll('.counter-buttons button').forEach((b, i) => b.addEventListener('click', () => {
            const n = document.getElementById('counter-value'), c = document.getElementById('total-clicks');
            n.textContent = +n.textContent + (i ? 1 : -1);
            c.textContent = +c.textContent + 1;
        }));
        document.querySelectorAll('form').forEach(f => f.addEventListener('submit', e => {
            e.preventDefault();
            if (!f.matches('.quotes-form')) return;
            const q = document.createElement('div'), words = document.createElement('p'), by = document.createElement('p');
            q.className = 'quote-item'; by.className = 'soft';
            words.textContent = `"${f.elements.quote.value}"`;
            by.textContent = f.elements.name.value || 'Anonymous';
            q.append(words, by);
            document.getElementById('no-quotes')?.remove();
            document.getElementById('quotes-list').prepend(q);
            f.reset();
        }));
    };
    setUp();

    // Moving between pages swaps the page in place, as the real site does. The
    // page's name goes in the address, so Back works.
    const page = /^(index|blog|life|finance|calculator|lost|projects|project-[a-z-]+|tag-[a-z-]+)$/;
    let here = (location.pathname.match(/([\w-]+)\.html$/) || [, 'index'])[1];
    if (!page.test(here)) here = 'index';
    const open = async (name, part) => {
        if (name !== here) {
            const answer = await fetch(name + '.html');
            if (!answer.ok) throw new Error('no page');
            const next = new DOMParser().parseFromString(await answer.text(), 'text/html');
            here = name;
            document.title = next.title;
            document.body.replaceWith(document.adoptNode(next.body));
            setUp();
            for (const file of ['matrix', 'pond']) {
                if (!document.querySelector({ matrix: '.plot', pond: '.pond' }[file])) continue;
                const s = document.createElement('script');
                s.src = document.querySelector('script[src*="trout.js"]').src.replace('trout.js', file + '.js');
                document.body.append(s);
            }
            document.body.dispatchEvent(new CustomEvent('htmx:afterSettle', { bubbles: true, detail: { boosted: true } }));
        }
        const to = part && document.getElementById(part);
        root.style.scrollBehavior = 'auto';
        to ? to.scrollIntoView() : scrollTo(0, 0);
        root.style.scrollBehavior = '';
    };
    document.addEventListener('click', e => {
        const a = e.target.closest?.('a[href]'), m = a && a.getAttribute('href').match(/^([\w-]+)\.html(?:#([\w-]+))?$/);
        if (!m || !page.test(m[1]) || e.metaKey || e.ctrlKey || e.shiftKey) return;
        e.preventDefault();
        open(m[1], m[2]).then(() => { if (location.hash.slice(1) !== m[1]) location.hash = m[1]; }, () => { location.href = a.href; });
    });
    addEventListener('hashchange', () => {
        const name = location.hash.slice(1) || 'index';
        if (page.test(name) && name !== here) open(name).catch(() => {});
    });
    const first = location.hash.slice(1);
    if (page.test(first) && first !== here) open(first).catch(() => {});
})();
