(() => {
    'use strict';
    const root = document.querySelector('#portal'), role = document.body.dataset.role, teacher = role === 'teacher',
        suppliedInvite = new URLSearchParams(location.search).get('invite') || '';
    let register = !!suppliedInvite;
    const esc = x => String(x ?? '').replace(/[&<>"']/g, c => ({
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#39;'
    }[c]));
    const api = window.apiRequest;

    function auth(error = '') {
        document.body.classList.remove('is-cabinet');
        const grant = teacher ? `<label>Код администратора<input class="invite-code" name="invite" autocomplete="one-time-code" required maxlength="11" placeholder="ABCDE-FGHIJ" value="${esc(suppliedInvite)}"></label>` : `<label>Ссылка-приглашение<input name="invite" required maxlength="512" placeholder="Вставьте ссылку полученную от преподавателя" value="${esc(suppliedInvite)}"></label>`;
        root.innerHTML = `<section class="auth-card"><a href="/">← На главную</a><div class="eyebrow" style="margin-top:2rem">${teacher ? 'Преподаватель' : 'Студент'} · ВУЦ</div><h1>${register ? 'Регистрация по приглашению' : 'Вход в кабинет'}</h1><div class="auth-switch"><button id="login-tab" class="${register ? 'secondary' : ''}">Вход</button><button id="register-tab" class="${register ? '' : 'secondary'}">Регистрация</button></div><form id="auth-form">${register ? `${grant}<label>ФИО<input name="name" autocomplete="name" required maxlength="200"></label>` : ''}<label>Электронная почта<input name="email" type="email" autocomplete="username" required maxlength="254"></label><label>Пароль<input name="password" type="password" autocomplete="${register ? 'new-password' : 'current-password'}" ${register ? 'minlength="10"' : ''} maxlength="256" required></label>${register ? `<p class="muted">${teacher ? 'Код выдаёт администратор и привязывает к вашей почте.' : 'Ссылка действует 2 дня.'} Пароль — не менее 10 символов.</p>` : ''}<p id="auth-error" role="alert" class="error" ${error ? '' : 'hidden'}>${esc(error)}</p><button type="submit">${register ? 'Зарегистрироваться' : 'Войти'}</button></form><p class="muted" style="margin-top:1.5rem"><a href="${teacher ? '/student' : '/teacher'}">${teacher ? 'Вход студента' : 'Вход преподавателя'}</a></p></section>`;
        document.querySelector('#login-tab').onclick = () => {
            register = false;
            auth()
        };
        document.querySelector('#register-tab').onclick = () => {
            register = true;
            auth()
        };
        document.querySelector('#auth-form').onsubmit = async e => {
            e.preventDefault();
            const body = Object.fromEntries(new FormData(e.target));
            window.pageLoader.show(register ? 'Создаём кабинет…' : 'Входим в кабинет…');
            try {
                await api('/auth/' + role + (register ? '/register' : '/login'), {method: 'POST', body});
                await load()
            } catch (err) {
                const el = document.querySelector('#auth-error');
                el.hidden = false;
                el.textContent = err.message
            } finally {
                window.pageLoader.hide()
            }
        };
        window.pageLoader.hide()
    }

    function cabinet(data) {
        document.body.classList.add('is-cabinet');
        const s = data.student, active = data.assignments.filter(a => a.active && !a.completed),
            past = data.assignments.filter(a => !a.active || a.completed);
        root.innerHTML = `<div class="portal"><header class="portal-head"><div><div class="eyebrow">Личный кабинет студента</div><h1>${esc(s.name)}</h1><p>Взвод ${esc(s.platoon)} · ${esc(s.email)}</p></div><button id="logout" class="secondary">Выйти</button></header><h2>Доступные тестирования (${active.length})</h2><div class="test-grid">${active.map(a => `<article class="test-card"><span class="status">${esc(a.status)}</span><h3>${esc(a.title)}</h3><p class="muted">Назначено ${new Date(a.created).toLocaleDateString('ru-RU')}</p>${a.parts ? `<p>Сдано частей ${a.parts.filter(p => p.submitted).length} из ${a.parts.length}</p>` : a.answered !== undefined ? `<p>${a.formId ? 'Заполнено разделов' : 'Сохранено'} ${a.answered} из ${a.total}${a.formId ? '' : ' ответов'}</p>` : ''}<button data-start="${a.id}">${a.sessionId ? (a.formId ? 'Продолжить заполнение' : 'Продолжить') : (a.formId ? 'Начать заполнение' : 'Начать тестирование')}</button></article>`).join('') || '<p class="muted">Сейчас нет доступных заданий. Назначения преподавателя появятся здесь.</p>'}</div><h2 style="margin-top:2rem">История назначений</h2><div class="test-grid">${past.map(a => `<article class="test-card"><span class="status">${a.completed ? 'Пройдено' : 'Назначение закрыто'}</span><h3>${esc(a.title)}</h3><p class="muted">${a.completed ? 'Завершено ' + new Date(a.finishedAt).toLocaleDateString('ru-RU') : 'Недоступно для прохождения'}</p>${a.completed && a.studentView ? `<button type="button" class="secondary" data-view-answers="${esc(a.sessionId)}">Посмотреть ответы</button>` : ''}${a.completed && a.printable ? `<a class="button secondary" href="/autobiography/print?role=student&id=${encodeURIComponent(a.sessionId)}">Автобиография для печати</a><a class="button secondary" href="/autobiography/questionnaire?role=student&id=${encodeURIComponent(a.sessionId)}">Анкета для печати</a>` : ''}</article>`).join('') || '<p class="muted">Завершённых заданий пока нет.</p>'}</div><section id="own-answers" class="surface own-answers" aria-live="polite" hidden></section><div id="cabinet-error" role="alert"></div></div>`;
        document.querySelector('#logout').onclick = async () => {
            const button = document.querySelector('#logout');
            button.disabled = true;
            window.pageLoader.show('Выходим…');
            try {
                await window.logoutToHome()
            } catch (error) {
                document.querySelector('#cabinet-error').innerHTML = `<p class="error">${esc(error.message)}</p>`;
                button.disabled = false;
                window.pageLoader.hide()
            }
        };
        // The student rereads an own submitted essay; nothing here can be changed.
        document.querySelectorAll('[data-view-answers]').forEach(b => b.onclick = async () => {
            const box = document.querySelector('#own-answers');
            b.disabled = true;
            try {
                const d = await api('/students/me/submissions/' + encodeURIComponent(b.dataset.viewAnswers) + '/answers');
                box.innerHTML = `<div class="own-answers-head"><h2>${esc(d.form.title)}: ваши ответы</h2><button type="button" class="secondary" id="close-answers">Закрыть</button></div><p class="muted">Эссе сдано, изменить ответы нельзя.</p>${window.formView.answers(d.form, d.submission, esc)}`;
                box.hidden = false;
                box.querySelector('#close-answers').onclick = () => {
                    box.hidden = true;
                    box.innerHTML = ''
                };
                box.scrollIntoView({behavior: 'smooth', block: 'start'})
            } catch (e) {
                document.querySelector('#cabinet-error').innerHTML = `<p class="error">${esc(e.message)}</p>`
            } finally {
                b.disabled = false
            }
        });
        document.querySelectorAll('[data-start]').forEach(b => b.onclick = async () => {
            window.pageLoader.show('Открываем задание…');
            try {
                const d = await api('/students/me/assignments/' + encodeURIComponent(b.dataset.start) + '/session', {method: 'POST'});
                location.href = d.url
            } catch (e) {
                window.pageLoader.hide();
                document.querySelector('#cabinet-error').innerHTML = `<p class="error">${esc(e.message)}</p>`
            }
        })
    }

    async function load() {
        try {
            const d = teacher ? await api('/teachers/me') : Object.assign({}, ...await Promise.all([api('/students/me'), api('/students/me/assignments')]));
            if (teacher) {
                location.replace('/research');
                return
            }
            cabinet(d);
            window.pageLoader.hide()
        } catch (e) {
            auth()
        }
    }

    load();
})();
