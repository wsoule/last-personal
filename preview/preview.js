// Preview only: tap to compare the two fonts.
(() => {
    const b = document.createElement('button'), root = document.documentElement;
    let other = location.hash === '#b';
    try { other = other || sessionStorage.font === 'b'; } catch {}
    const set = () => {
        root.style.setProperty('--text', other ? '"Hanken Grotesk", sans-serif' : '"Libre Franklin", sans-serif');
        b.textContent = other ? 'Font B' : 'Font A';
        try { sessionStorage.font = other ? 'b' : 'a'; } catch {}
    };
    b.style.cssText = 'position:fixed;z-index:9;left:12px;bottom:12px;min-height:40px;padding:0 14px;font:600 14px sans-serif;color:#fff;background:#211d1a;border-radius:20px;box-shadow:0 2px 10px #0004';
    b.onclick = () => { other = !other; set(); };
    document.body.append(b); set();
})();
// Preview only: there is no server here, so the counter and quotes stay on this page.
document.querySelectorAll('.counter-buttons button').forEach((b, i) => b.addEventListener('click', () => {
    const n = document.getElementById('counter-value'), c = document.getElementById('total-clicks');
    n.textContent = +n.textContent + (i ? 1 : -1); c.textContent = +c.textContent + 1;
}));
document.querySelectorAll('form').forEach(f => f.addEventListener('submit', e => {
    e.preventDefault();
    if (!f.matches('.quotes-form')) return;
    const q = document.createElement('div'), t = document.createElement('p'), by = document.createElement('p');
    q.className = 'quote-item'; by.className = 'soft';
    t.textContent = `"${f.quote.value}"`; by.textContent = f.elements.name.value || 'Anonymous';
    q.append(t, by); document.getElementById('no-quotes')?.remove(); document.getElementById('quotes-list').prepend(q); f.reset();
}));
