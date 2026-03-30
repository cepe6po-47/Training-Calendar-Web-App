const API_BASE = '/api';

function getHeaders() {
    const userId = localStorage.getItem('user_id');
    return {
        'Content-Type': 'application/json',
        ...(userId ? { 'X-User-Id': userId } : {})
    };
}

async function apiRequest(url, options = {}) {
    const response = await fetch(`${API_BASE}${url}`, {
        ...options,
        headers: {
            ...getHeaders(),
            ...options.headers
        }
    });
    if (!response.ok) {
        const text = await response.text();
        throw new Error(text || response.statusText);
    }
    if (response.status === 204) return null;
    return response.json();
}

export function apiGet(url) {
    return apiRequest(url);
}

export function apiPost(url, data) {
    return apiRequest(url, {
        method: 'POST',
        body: JSON.stringify(data)
    });
}

export function apiPut(url, data) {
    return apiRequest(url, {
        method: 'PUT',
        body: JSON.stringify(data)
    });
}

export function apiDelete(url) {
    return apiRequest(url, { method: 'DELETE' });
}