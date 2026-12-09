// «Выгрузки»: tables of the students in Excel (decided 8 December 2026) — the
// results of the test (the latest testing or every testing) and the potential
// by the autobiography, for one platoon or all of them.
(() => {
    'use strict';
    const FILES = [
        {id: 'test-latest', icon: 'chart', title: 'Результаты теста', note: 'Строка — студент, по последнему завершённому тестированию: средние по показателям, баллы и уровни методик, уровни компонентов и видов деятельности.', href: '/api/v1/exports/test.xlsx'},
        {id: 'test-all', icon: 'calendar', title: 'Все тестирования', note: 'Те же числа по каждому тестированию студента — для динамики. Строка — студент и дата.', href: '/api/v1/exports/test.xlsx', all: true},
        {id: 'potential', icon: 'star', title: 'Потенциал из автобиографии', note: 'Строка — студент, по последней сданной автобиографии: уровень по шести направлениям и направления с высоким уровнем.', href: '/api/v1/exports/potential.xlsx'}
    ];

    window.teacherExports = async function ({view, api, esc}) {
        view.innerHTML = '<header class="page-heading"><div><div class="eyebrow">Кабинет преподавателя</div><h1>Выгрузки</h1><p class="muted">Таблицы по студентам в Excel. Числа — те же, что на экранах кабинета: самоотчёт студентов, без общего балла.</p></div></header><section class="surface exports"><p role="status">Загрузка списка взводов…</p></section>';
        const root = view.querySelector('.exports');
        let platoons = [];
        try {
            const data = await api('/teachers/me/platoons');
            platoons = (data.platoons || []).map(p => p.name).filter(Boolean).sort((a, b) => a.localeCompare(b, 'ru', {numeric: true}));
        } catch (_) {
            // Without the list all platoons are exported together.
        }
        if (!root.isConnected) return;
        let platoon = '';
        const link = file => {
            const query = new URLSearchParams();
            if (platoon) query.set('group', platoon);
            if (file.all) query.set('all', '1');
            return file.href + (query.toString() ? '?' + query : '');
        };
        function draw() {
            root.innerHTML = `<div class="toolbar"><label>Взвод<select id="export-platoon"><option value="">Все взводы</option>${platoons.map(p => `<option value="${esc(p)}" ${p === platoon ? 'selected' : ''}>${esc(p)}</option>`).join('')}</select></label></div>
   <div class="path-tiles exports-tiles">${FILES.map(f => `<a class="path-tile" href="${esc(link(f))}" download><span class="metric-emblem"><img class="ui-icon" src="/assets/images/icons/${f.icon}.svg" alt="" width="26" height="26"></span><b>${esc(f.title)}</b><small>${esc(f.note)}</small><span class="button secondary">Скачать .xlsx</span></a>`).join('')}</div>
   <p class="muted">В файл попадают только ваши студенты. Пустая ячейка — студент не ответил на все вопросы шкалы или методику ему не назначали.</p>`;
            root.querySelector('#export-platoon').onchange = event => {
                platoon = event.target.value;
                draw();
            };
        }
        draw();
    };
})();
