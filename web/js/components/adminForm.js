import { apiPost, apiPut, apiGet } from '../api.js';
import { showLoading, hideLoading, showError, escapeHtml } from '../utils.js';

export async function renderAdminForm(trainingId = null) {
    const app = document.getElementById('app');
    let training = null;
    if (trainingId) {
        showLoading(app);
        try {
            training = await apiGet(`/trainings/${trainingId}`);
            hideLoading(app);
        } catch (err) {
            hideLoading(app);
            showError(app, err.message);
            return;
        }
    }

    const isEdit = !!training;
    const html = `
        <h1>${isEdit ? 'Редактировать тренинг' : 'Создать новый тренинг'}</h1>
        <form id="trainingForm">
            <div class="form-group">
                <label for="title">Название *</label>
                <input type="text" id="title" required value="${escapeHtml(training?.title || '')}">
            </div>
            <div class="form-group">
                <label for="description">Описание</label>
                <textarea id="description">${escapeHtml(training?.description || '')}</textarea>
            </div>
            <div class="form-group">
                <label for="trainer_name">Тренер *</label>
                <input type="text" id="trainer_name" required value="${escapeHtml(training?.trainer_name || '')}">
            </div>
            <div class="form-group">
                <label for="date_time">Дата и время *</label>
                <input type="datetime-local" id="date_time" required value="${training ? formatDateTimeLocal(training.date_time) : ''}">
            </div>
            <div class="form-group">
                <label for="capacity">Вместимость *</label>
                <input type="number" id="capacity" required min="1" value="${training?.capacity || ''}">
            </div>
            <div class="form-group">
                <label for="status">Статус</label>
                <select id="status">
                    <option value="planned" ${training?.status === 'planned' ? 'selected' : ''}>Планируется</option>
                    <option value="completed" ${training?.status === 'completed' ? 'selected' : ''}>Завершён</option>
                    <option value="canceled" ${training?.status === 'canceled' ? 'selected' : ''}>Отменён</option>
                </select>
            </div>
            <button type="submit">${isEdit ? 'Сохранить' : 'Создать'}</button>
            <a href="/trainings" data-link>Отмена</a>
        </form>
    `;
    app.innerHTML = html;

    document.getElementById('trainingForm').addEventListener('submit', async (e) => {
        e.preventDefault();
        const data = {
            title: document.getElementById('title').value.trim(),
            description: document.getElementById('description').value.trim(),
            trainer_name: document.getElementById('trainer_name').value.trim(),
            date_time: new Date(document.getElementById('date_time').value).toISOString(),
            capacity: parseInt(document.getElementById('capacity').value),
            status: document.getElementById('status').value,
        };
        if (!data.title || !data.trainer_name || !data.date_time || isNaN(data.capacity)) {
            alert('Заполните обязательные поля');
            return;
        }
        try {
            if (isEdit) {
                await apiPut(`/trainings/${training.id}`, data);
                alert('Тренинг обновлён');
                window.history.pushState({}, '', `/trainings/${training.id}`);
                window.dispatchEvent(new PopStateEvent('popstate'));
            } else {
                const newTraining = await apiPost('/trainings', data);
                window.history.pushState({}, '', `/trainings/${newTraining.id}`);
                window.dispatchEvent(new PopStateEvent('popstate'));
            }
        } catch (err) {
            alert(err.message);
        }
    });
}

function formatDateTimeLocal(dateStr) {
    const date = new Date(dateStr);
    return date.toISOString().slice(0, 16);
}