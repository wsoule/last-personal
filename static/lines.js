// Lists of projects show one picture at a time beside them: the last one you
// pointed at. Without this script it is always the first.
if (!window.peeking) {
    window.peeking = true;
    const peek = e => {
        const row = e.target.closest?.('.peeks .lines > li');
        if (!row || row.classList.contains('on')) return;
        row.parentElement.querySelector('.on')?.classList.remove('on');
        row.classList.add('on');
    };
    addEventListener('pointerover', peek);
    addEventListener('focusin', peek);
}
