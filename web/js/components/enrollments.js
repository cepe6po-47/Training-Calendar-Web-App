import { apiGet, apiPut, apiDelete } from '../api.js';
import { formatDateTime, showLoading, hideLoading, showError, escapeHtml, translateEnrollmentStatus } from '../utils.js';

export async function renderEnrollments(trainingId) {
    const app = document.getElementById('app');
    showLoading(app);
    try {
        const enrollments = await apiGet(`/trainings/${trainingId}/enrollments`);
        hideLoading(app);
        if (!enrollments || enrollments.length === 0) {
            app.innerHTML = `<h1>Участники тренинга #${trainingId}</h1><p>Нет записей.</p><a href="/trainings" data-link>← Назад</a>`;
            return;
        }
        const html = `
            <h1>Участники тренинга</h1>
            <table>
                <thead>
                    <tr>
                        <th>Сотрудник</th>
                        <th>Дата записи</th>
                        <th>Статус</th>
                        <th>Действия</th>
                    </tr>
                </thead>
                <tbody>
                    ${enrollments.map(e => `
                        <tr data-enrollment-id="${e.id}">
                            <td>${escapeHtml(e.user_name)}</td>
                            <td>${formatDateTime(e.created_at)}</td>
                            <td class="enrollment-status-cell">${translateEnrollmentStatus(e.status)}</td>
                            <td>
                                <select class="edit-status" data-id="${e.id}" data-status="${e.status}">
                                    <option value="active" ${e.status === 'active' ? 'selected' : ''}>Активна</option>
                                    <option value="canceled" ${e.status === 'canceled' ? 'selected' : ''}>Отменена</option>
                                </select>
                                <button class="save-status" data-id="${e.id}">Сохранить</button>
                                <button class="delete-enrollment" data-id="${e.id}">Удалить</button>
                            </td>
                        </tr>
                    `).join('')}
                </tbody>
            </table>
            <a href="/trainings" data-link>← Назад</a>
        `;
        app.innerHTML = html;

        // Сохранение нового статуса
        document.querySelectorAll('.save-status').forEach(btn => {
            btn.addEventListener('click', async () => {
                const enrollmentId = btn.dataset.id;
                const select = btn.parentElement.querySelector('.edit-status');
                const newStatus = select.value;
                try {
                    await apiPut(`/enrollments/${enrollmentId}`, { status: newStatus });
                    const statusCell = btn.closest('tr').querySelector('.enrollment-status-cell');
                    if (statusCell) statusCell.innerText = translateEnrollmentStatus(newStatus);
                    // Обновляем атрибут data-status в select
                    select.setAttribute('data-status', newStatus);
                    alert('Статус обновлён');
                } catch (err) {
                    alert(err.message);
                }
            });
        });

        // Удаление записи
        document.querySelectorAll('.delete-enrollment').forEach(btn => {
            btn.addEventListener('click', async () => {
                const enrollmentId = btn.dataset.id;
                if (confirm('Удалить запись?')) {
                    try {
                        await apiDelete(`/enrollments/${enrollmentId}`);
                        const row = btn.closest('tr');
                        if (row) row.remove();
                        alert('Запись удалена');
                        if (document.querySelectorAll('tbody tr').length === 0) {
                            app.innerHTML = `<h1>Участники тренинга #${trainingId}</h1><p>Нет записей.</p><a href="/trainings" data-link>← Назад</a>`;
                        }
                    } catch (err) {
                        alert(err.message);
                    }
                }
            });
        });
    } catch (err) {
        hideLoading(app);
        showError(app, err.message);
    }
}