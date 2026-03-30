import { apiGet } from './api.js';

let users = [];
let currentUser = null;

export async function initAuth() {
    try {
        users = await apiGet('/users');
        const savedId = localStorage.getItem('user_id');
        if (savedId) {
            currentUser = users.find(u => u.id == savedId) || null;
        }
    } catch (err) {
        console.error('Failed to load users', err);
        users = [];
    }
}

export function getUsers() {
    return users;
}

export function setCurrentUser(user) {
    currentUser = user;
    if (user) {
        localStorage.setItem('user_id', user.id);
    } else {
        localStorage.removeItem('user_id');
    }
}

export function getUser() {
    return currentUser;
}