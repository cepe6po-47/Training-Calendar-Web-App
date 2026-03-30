export function translateStatus(status) {
    const map = {
        'planned': 'Планируется',
        'completed': 'Завершён',
        'canceled': 'Отменён'
    };
    return map[status] || status;
}

export function translateEnrollmentStatus(status) {
    return status === 'active' ? 'Активна' : 'Отменена';
}

export function formatDateTime(dateStr) {
    const date = new Date(dateStr);
    return date.toLocaleString('ru-RU', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
    });
}

export function formatDate(dateStr) {
    const date = new Date(dateStr);
    return date.toISOString().split('T')[0];
}

export function formatDateTimeLocal(dateStr) {
    const date = new Date(dateStr);
    return date.toISOString().slice(0, 16);
}

export function showLoading(container) {
    container.innerHTML = '<div class="loader">Загрузка...</div>';
}

export function hideLoading(container) {
    const loader = container.querySelector('.loader');
    if (loader) loader.remove();
}

export function showError(container, message) {
    container.innerHTML = `<div class="error">${escapeHtml(message)}</div>`;
}

export function escapeHtml(str) {
    if (!str) return '';
    return str
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#39;');
}