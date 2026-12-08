// The questionnaire of the center by its paper form (decided 8 December 2026):
// the program fills it from a submitted autobiography; what the autobiography
// does not ask stays a blank line to write by hand. The teacher opens it with
// ?id=…, the student with ?id=…&role=student, the window of the teacher with
// &embed=1. Printing leaves only the sheet.
(() => {
    const root = document.getElementById('sheet-root');
    const params = new URLSearchParams(location.search);
    const student = params.get('role') === 'student';
    const id = params.get('id') || '';
    const embed = params.get('embed') === '1';
    if (embed) document.body.classList.add('embedded');
    const back = student ? '/student' : '/research';
    const esc = x => String(x ?? '').replace(/[&<>"']/g, c => ({
        '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
    })[c]);

    const field = f => `<span class="q-field${f.value ? '' : ' q-blank'}"><span class="q-label">${esc(f.label)}${f.note ? ` <small>(${esc(f.note)})</small>` : ''}:</span><span class="q-line">${esc(f.value)}</span>${f.choices && !f.value ? `<span class="q-choices">${esc(f.choices)}</span>` : ''}</span>`;

    function item(i) {
        const lettered = /^[а-я]$/.test(i.number);
        const head = lettered ? `${esc(i.number)}) ${esc(i.title)}` : `${esc(i.number)}.${i.title ? ' ' + esc(i.title) + ':' : ''}`;
        return `<div class="q-item${lettered ? ' q-part' : ''}"><span class="q-number">${head}</span>${(i.fields || []).map(field).join('')}</div>`;
    }

    function draw(d) {
        document.title = `Анкета — ${d.student} · ВУЦ`;
        root.innerHTML = `${embed ? '' : `<nav class="sheet-tools" aria-label="Действия"><a href="${back}">← В кабинет</a><button type="button" id="print-sheet">Печать</button></nav>`}
<article class="sheet questionnaire" aria-label="Анкета"><h1>Анкета</h1>${d.items.map(item).join('')}<footer class="sheet-sign"><span>${esc(d.date)}</span><span class="sign-line">(подпись)</span><span>${esc(d.surname)}</span></footer></article>`;
        root.querySelector('#print-sheet')?.addEventListener('click', () => window.print());
    }

    window.apiRequest((student ? '/students/me/submissions/' : '/submissions/') + encodeURIComponent(id) + '/questionnaire')
        .then(draw)
        .catch(e => {
            root.innerHTML = `<p class="sheet-status error" role="alert">${esc(e.message)}</p><p class="sheet-status"><a href="${back}">В кабинет</a></p>`;
        });
})();
