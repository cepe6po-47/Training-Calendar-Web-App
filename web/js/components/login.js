import { getUsers, setCurrentUser } from '../auth.js';
import { escapeHtml } from '../utils.js';

export function renderLogin() {
    const app = document.getElementById('app');
    const users = getUsers();

    if (!users || users.length === 0) {
        app.innerHTML = '<div class="error">Не удалось загрузить список пользователей</div>';
        return;
    }

    const html = `
        <h1>Выберите пользователя</h1>
        <form id="loginForm">
            <div class="form-group">
                <label for="userId">Пользователь:</label>
                <select id="userId" required>
                    <option value="">-- Выберите --</option>
                    ${users.map(u => `<option value="${u.id}">${escapeHtml(u.name)} (${u.role})</option>`).join('')}
                </select>
            </div>
            <button type="submit">Войти</button>
        </form>
    `;

    app.innerHTML = html;

    document.getElementById('loginForm').addEventListener('submit', (e) => {
        e.preventDefault();
        const userId = parseInt(document.getElementById('userId').value);
        const user = users.find(u => u.id === userId);
        if (user) {
            setCurrentUser(user);
            window.history.pushState({}, '', '/trainings');
            window.dispatchEvent(new PopStateEvent('popstate'));
        }
    });
}