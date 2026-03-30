import { initAuth, getUser, setCurrentUser } from './auth.js';
import { renderLogin } from './components/login.js';
import { renderTrainings } from './components/trainings.js';
import { renderTrainingDetail } from './components/trainingDetail.js';
import { renderMyTrainings } from './components/myTrainings.js';
import { renderAdminForm } from './components/adminForm.js';
import { renderEnrollments } from './components/enrollments.js';

const routes = {
    '/login': renderLogin,
    '/trainings': renderTrainings,
    '/trainings/my-enrollments': renderMyTrainings,
    '/admin/trainings': renderAdminForm,
};

function updateNavigation(user) {
    const dynamicNav = document.getElementById('dynamicNav');
    const logoutBtn = document.getElementById('logoutBtn');
    if (!dynamicNav || !logoutBtn) return;
    if (!user) {
        dynamicNav.innerHTML = '';
        logoutBtn.style.display = 'none';
        return;
    }
    if (user.role === 'admin') {
        dynamicNav.innerHTML = '<a href="/admin/trainings" data-link>Создать тренинг</a>';
    } else if (user.role === 'employee') {
        dynamicNav.innerHTML = '<a href="/trainings/my-enrollments" data-link>Мои тренинги</a>';
    }
    logoutBtn.style.display = 'inline-block';
}

function router() {
    const path = window.location.pathname;
    const query = window.location.search;
    const app = document.getElementById('app');
    const user = getUser();

    if (!user && path !== '/login') {
        window.history.pushState({}, '', '/login');
        router();
        return;
    }

    updateNavigation(user);

    // Маршрут для участников тренинга
    if (path.match(/^\/trainings\/\d+\/enrollments$/)) {
        const id = path.split('/')[2];
        renderEnrollments(id);
        return;
    }

    // Динамический маршрут /trainings/:id
    if (path.startsWith('/trainings/') && path !== '/trainings/my-enrollments' && !path.endsWith('/enrollments')) {
        const id = path.split('/')[2];
        if (id && !isNaN(id)) {
            renderTrainingDetail(id);
            return;
        }
    }

    // Маршрут /admin/trainings с возможным id в query
    if (path === '/admin/trainings') {
        const urlParams = new URLSearchParams(query);
        const trainingId = urlParams.get('id');
        renderAdminForm(trainingId);
        return;
    }

    // Остальные статические маршруты
    const render = routes[path];
    if (render) {
        render();
    } else {
        app.innerHTML = '<h1>404 - Страница не найдена</h1>';
    }
}

window.addEventListener('popstate', router);

document.addEventListener('click', (e) => {
    if (e.target.matches('[data-link]')) {
        e.preventDefault();
        const href = e.target.getAttribute('href');
        window.history.pushState({}, '', href);
        router();
    }
});

initAuth().then(() => {
    router();
}).catch(() => {
    router();
});

// Обработчик выхода
const logoutBtn = document.getElementById('logoutBtn');
if (logoutBtn) {
    logoutBtn.addEventListener('click', (e) => {
        e.preventDefault();
        setCurrentUser(null);
        window.history.pushState({}, '', '/login');
        router();
    });
}