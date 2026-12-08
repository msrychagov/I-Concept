// Запрет копирования вопросов на страницах студента (тест, автобиография, эссе):
// текст вопросов и вариантов нельзя выделить, скопировать, вырезать, перетащить
// и распечатать. В полях ввода всё работает как обычно — студент может
// копировать и вставлять свой ответ.
(() => {
    const editable = el => !!(el && el.closest && el.closest('input, textarea, select, [contenteditable=""], [contenteditable="true"]'));
    const block = event => { if (!editable(event.target)) event.preventDefault(); };
    document.documentElement.classList.add('no-copy');
    ['copy', 'cut', 'contextmenu', 'dragstart', 'selectstart'].forEach(type => document.addEventListener(type, block, true));
    document.addEventListener('keydown', event => {
        if (!(event.ctrlKey || event.metaKey)) return;
        const key = (event.key || '').toLowerCase();
        if (['p', 's', 'u'].includes(key) || ((key === 'c' || key === 'x' || key === 'a') && !editable(event.target))) event.preventDefault();
    }, true);
})();
