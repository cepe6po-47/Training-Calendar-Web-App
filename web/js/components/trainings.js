import { apiGet, apiPost } from '../api.js';
import { formatDateTime, showLoading, hideLoading, showError, escapeHtml, translateStatus } from '../utils.js';
import { getUser } from '../auth.js';

export async function renderTrainings() {
    const app = document.getElementById('app');
    showLoading(app);
    try {
        const trainings = await apiGet('/trainings');
        hideLoading(app);
        if (!trainings || trainings.length === 0) {
            app.innerHTML = '<p>Нет тренингов</p>';
            return;
        }
        const user = getUser();
        const html = `
            <h1>Календарь тренингов</h1>
            <div class="filters">
                <label for="statusFilter">Статус:</label>
                <select id="statusFilter">
                    <option value="">Все</option>
                    <option value="planned">Планируется</option>
                    <option value="completed">Завершён</option>
                    <option value="canceled">Отменён</option>
                </select>
                <label for="dateFilter">Дата:</label>
                <input type="date" id="dateFilter">
                <button id="applyFilters">Применить</button>
            </div>
            <div id="trainingsList"></div>
        `;
        app.innerHTML = html;
        const trainingsList = document.getElementById('trainingsList');
        
        const renderList = (filtered) => {
            trainingsList.innerHTML = filtered.map(t => `
                <article class="training-card">
                    <h2><a href="/trainings/${t.id}" data-link>${escapeHtml(t.title)}</a></h2>
                    <p>Тренер: ${escapeHtml(t.trainer_name)}</p>
                    <p>Дата: ${formatDateTime(t.date_time)}</p>
                    <p>Мест: ${t.available_seats} / ${t.capacity}</p>
                    <p>Статус: ${translateStatus(t.status)}</p>
                    ${user && user.role === 'employee' && t.status === 'planned' ? `<button class="enroll-btn" data-id="${t.id}">Записаться</button>` : ''}
                </article>
            `).join('');
            
            // Привязываем обработчики к кнопкам записи после вставки
            document.querySelectorAll('.enroll-btn').forEach(btn => {
                btn.removeEventListener('click', enrollHandler);
                btn.addEventListener('click', enrollHandler);
            });
        };

        const enrollHandler = async (e) => {
            const btn = e.currentTarget;
            const id = btn.dataset.id;
            try {
                await apiPost(`/trainings/${id}/enroll`, {});
                alert('Вы записаны!');
                btn.textContent = 'Вы записаны';
                btn.disabled = true;
                // Обновляем список тренингов, чтобы отобразить изменения (опционально)
                // Можно перезагрузить страницу или обновить только кнопку
            } catch (err) {
                alert(err.message);
            }
        };

        renderList(trainings);

        // Фильтры
        document.getElementById('applyFilters').addEventListener('click', async () => {
            const status = document.getElementById('statusFilter').value;
            const date = document.getElementById('dateFilter').value;
            try {
                const filtered = await apiGet(`/trainings?status=${status}&date=${date}`);
                renderList(filtered || []);
            } catch (err) {
                console.error(err);
            }
        });

    } catch (err) {
        hideLoading(app);
        showError(app, err.message);
    }
}