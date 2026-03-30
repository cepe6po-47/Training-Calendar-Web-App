import { apiGet, apiPost } from '../api.js';
import { formatDateTime, showLoading, hideLoading, showError, escapeHtml, translateEnrollmentStatus } from '../utils.js';

export async function renderMyTrainings() {
    const app = document.getElementById('app');
    showLoading(app);
    try {
        const enrollments = await apiGet('/trainings/my-enrollments');
        hideLoading(app);
        if (!enrollments || enrollments.length === 0) {
            app.innerHTML = '<h1>Мои тренинги</h1><p>Вы ещё не записаны ни на один тренинг.</p>';
            return;
        }
        const html = `
            <h1>Мои тренинги</h1>
            <div id="enrollmentsList"></div>
        `;
        app.innerHTML = html;
        const listDiv = document.getElementById('enrollmentsList');
        listDiv.innerHTML = enrollments.map(e => `
            <article class="training-card" data-training-id="${e.training_id}">
                <h2>${escapeHtml(e.title)}</h2>
                <p>Тренер: ${escapeHtml(e.trainer_name)}</p>
                <p>Дата: ${formatDateTime(e.date_time)}</p>
                <p class="enrollment-status">Статус записи: ${translateEnrollmentStatus(e.enrollment_status)}</p>
                ${e.status === 'planned' ? `<button class="cancelBtn" data-id="${e.training_id}">Отменить запись</button>` : ''}
            </article>
        `).join('');

        // Добавляем обработчики отмены
        document.querySelectorAll('.cancelBtn').forEach(btn => {
            btn.addEventListener('click', async () => {
                const trainingId = btn.dataset.id;
                try {
                    await apiPost(`/trainings/${trainingId}/cancel-enroll`, {});
                    const card = btn.closest('.training-card');
                    if (card) {
                        const statusP = card.querySelector('.enrollment-status');
                        if (statusP) statusP.innerText = 'Статус записи: Отменена';
                    }
                    btn.remove();
                    alert('Вы отменили обучение');
                } catch (err) {
                    alert(err.message);
                }
            });
        });
    } catch (err) {
        hideLoading(app);
        showError(app, err.message);
    }
}