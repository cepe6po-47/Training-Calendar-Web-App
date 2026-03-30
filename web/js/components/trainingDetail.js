import { apiGet, apiPost, apiDelete } from '../api.js';
import { getUser } from '../auth.js';
import { formatDateTime, showLoading, hideLoading, showError, escapeHtml, translateStatus } from '../utils.js';

export async function renderTrainingDetail(id) {
    const app = document.getElementById('app');
    showLoading(app);
    try {
        const training = await apiGet(`/trainings/${id}`);
        hideLoading(app);
        const user = getUser();
        const isPlanned = training.status === 'planned';
        let enrollButton = '';
        if (user && user.role === 'employee' && isPlanned) {
            enrollButton = `<button id="enrollBtn">Записаться</button>`;
        }

        // Ссылки для администратора
        let adminLinks = '';
        if (user && user.role === 'admin') {
            adminLinks = `
                <div class="admin-actions">
                    <a href="/admin/trainings?id=${id}" data-link>Редактировать</a>
                    <a href="/trainings/${id}/enrollments" data-link>Участники</a>
                </div>
            `;
        }

        const html = `
            <h1>${escapeHtml(training.title)}</h1>
            <section>
                <h2>Описание</h2>
                <p>${escapeHtml(training.description || 'Нет описания')}</p>
                <p><strong>Тренер:</strong> ${escapeHtml(training.trainer_name)}</p>
                <p><strong>Дата и время:</strong> ${formatDateTime(training.date_time)}</p>
                <p><strong>Мест:</strong> ${training.available_seats} / ${training.capacity}</p>
                <p><strong>Статус:</strong> ${translateStatus(training.status)}</p>
            </section>
            <div id="enrollControls">
                ${enrollButton}
            </div>
            <div id="enrollStatus"></div>
            ${adminLinks}
            <a href="/trainings" data-link>← Назад к списку</a>
        `;
        app.innerHTML = html;

        // Обработка записи
        if (enrollButton) {
            const enrollBtn = document.getElementById('enrollBtn');
            if (enrollBtn) {
                enrollBtn.addEventListener('click', async () => {
                    try {
                        await apiPost(`/trainings/${id}/enroll`, {});
                        const statusDiv = document.getElementById('enrollStatus');
                        if (statusDiv) statusDiv.innerHTML = '<div class="success">Вы записаны!</div>';
                        const btn = document.getElementById('enrollBtn');
                        if (btn) btn.remove();
                    } catch (err) {
                        const statusDiv = document.getElementById('enrollStatus');
                        if (statusDiv) statusDiv.innerHTML = `<div class="error">${err.message}</div>`;
                    }
                });
            }
        }
    } catch (err) {
        hideLoading(app);
        showError(app, err.message);
    }
}