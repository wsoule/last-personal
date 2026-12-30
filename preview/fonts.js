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
