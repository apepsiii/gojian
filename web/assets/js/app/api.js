/**
 * CandyCBT — api.js
 * Fetch wrapper yang otomatis:
 *   - Menyisipkan Authorization header dari sessionStorage
 *   - Menyisipkan X-CSRF-Token header dari cookie "_csrf" untuk mutating requests
 *   - Mencoba refresh token sekali jika dapat 401
 *   - Redirect ke login jika refresh gagal
 *
 * Penggunaan:
 *   const data = await apiFetch('/admin/exams');
 *   const data = await apiFetch('/admin/exams', { method: 'POST', body: JSON.stringify({...}) });
 */

const API_BASE = '/api/v1';

/**
 * Ambil access token dari sessionStorage
 */
function getAccessToken() {
    return sessionStorage.getItem('access_token');
}

/**
 * Ambil refresh token dari localStorage
 */
function getRefreshToken() {
    return localStorage.getItem('refresh_token');
}

/**
 * Simpan token setelah refresh berhasil
 */
function saveTokens(accessToken, refreshToken) {
    sessionStorage.setItem('access_token', accessToken);
    if (refreshToken) {
        localStorage.setItem('refresh_token', refreshToken);
    }
}

/**
 * Baca nilai cookie berdasarkan nama.
 * Echo CSRF middleware set cookie "_csrf" yang bisa dibaca JS (HttpOnly=false).
 */
function getCookie(name) {
    const value = `; ${document.cookie}`;
    const parts = value.split(`; ${name}=`);
    if (parts.length === 2) return parts.pop().split(';').shift();
    return null;
}

/**
 * Ambil CSRF token dari cookie "_csrf".
 * Jika belum ada (halaman baru dimuat), fetch dulu dari /api/v1/csrf-token
 * agar Echo set cookie-nya.
 */
let _csrfToken = null;

async function getCSRFToken() {
    // Coba baca dari cookie terlebih dahulu
    const fromCookie = getCookie('_csrf');
    if (fromCookie) {
        _csrfToken = fromCookie;
        return _csrfToken;
    }
    // Belum ada cookie — panggil endpoint untuk memicu Echo set cookie
    if (!_csrfToken) {
        try {
            const res = await fetch(`${API_BASE}/csrf-token`, { method: 'GET' });
            const json = await res.json();
            _csrfToken = json?.data?.csrf_token || getCookie('_csrf') || '';
        } catch {
            _csrfToken = '';
        }
    }
    return _csrfToken;
}

/**
 * Coba refresh access token menggunakan refresh_token
 * Return true jika berhasil, false jika gagal
 */
async function tryRefreshToken() {
    const refreshToken = getRefreshToken();
    if (!refreshToken) return false;

    try {
        const csrfToken = await getCSRFToken();
        const res = await fetch(`${API_BASE}/auth/refresh`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'X-CSRF-Token': csrfToken,
            },
            body: JSON.stringify({ refresh_token: refreshToken }),
        });
        if (!res.ok) return false;

        const json = await res.json();
        if (json.data && json.data.access_token) {
            saveTokens(json.data.access_token, json.data.refresh_token || null);
            return true;
        }
        return false;
    } catch {
        return false;
    }
}

/**
 * Redirect ke halaman login yang sesuai berdasarkan URL saat ini
 */
function redirectToLogin() {
    const isStudent = window.location.pathname.includes('/student/');
    const loginUrl = isStudent
        ? '/student/auth/login.html'
        : '/backpanel/auth/login.html';
    // Hindari loop redirect
    if (!window.location.pathname.includes('login.html')) {
        window.location.href = loginUrl;
    }
}

/**
 * Fungsi utama: fetch ke API dengan auth header otomatis
 *
 * @param {string} endpoint  - Path setelah /api/v1, misal: '/admin/exams'
 * @param {RequestInit} options - fetch options (method, body, headers, dll.)
 * @param {boolean} _retry   - internal flag, jangan diisi manual
 * @returns {Promise<any>}   - Parsed JSON response (field `data`)
 * @throws {Error}           - Jika response bukan ok (setelah retry)
 */
async function apiFetch(endpoint, options = {}, _retry = false) {
    const token = getAccessToken();
    const method = (options.method || 'GET').toUpperCase();

    // Untuk mutating requests, sertakan CSRF token
    const isMutating = ['POST', 'PUT', 'PATCH', 'DELETE'].includes(method);
    const csrfToken = isMutating ? await getCSRFToken() : null;

    const headers = {
        'Content-Type': 'application/json',
        ...(options.headers || {}),
    };
    if (token) {
        headers['Authorization'] = `Bearer ${token}`;
    }
    if (csrfToken) {
        headers['X-CSRF-Token'] = csrfToken;
    }

    const response = await fetch(`${API_BASE}${endpoint}`, {
        ...options,
        headers,
    });

    // Token expired — coba refresh sekali
    if (response.status === 401 && !_retry) {
        const refreshed = await tryRefreshToken();
        if (refreshed) {
            return apiFetch(endpoint, options, true);
        }
        // Refresh gagal — keluar
        localStorage.removeItem('refresh_token');
        localStorage.removeItem('user_info');
        sessionStorage.removeItem('access_token');
        redirectToLogin();
        throw new Error('Session habis, silakan login kembali.');
    }

    // Forbidden
    if (response.status === 403) {
        throw new Error('Anda tidak memiliki akses ke fitur ini.');
    }

    // Parse JSON
    let json;
    try {
        json = await response.json();
    } catch {
        throw new Error(`Server mengembalikan response tidak valid (${response.status})`);
    }

    if (!response.ok) {
        // Gunakan pesan dari server jika ada
        const msg = json?.message || json?.error || `Error ${response.status}`;
        throw new Error(msg);
    }

    return json;
}

/**
 * apiFetchForm — untuk upload file (FormData), tidak set Content-Type
 * agar browser otomatis set multipart boundary.
 * CSRF token tetap disisipkan via X-CSRF-Token header.
 */
async function apiFetchForm(endpoint, formData, _retry = false) {
    const token = getAccessToken();
    const csrfToken = await getCSRFToken();

    const headers = {};
    if (token) headers['Authorization'] = `Bearer ${token}`;
    if (csrfToken) headers['X-CSRF-Token'] = csrfToken;

    const response = await fetch(`${API_BASE}${endpoint}`, {
        method: 'POST',
        headers,
        body: formData,
    });

    if (response.status === 401 && !_retry) {
        const refreshed = await tryRefreshToken();
        if (refreshed) return apiFetchForm(endpoint, formData, true);
        localStorage.removeItem('refresh_token');
        localStorage.removeItem('user_info');
        sessionStorage.removeItem('access_token');
        redirectToLogin();
        throw new Error('Session habis, silakan login kembali.');
    }

    let json;
    try {
        json = await response.json();
    } catch {
        throw new Error(`Server mengembalikan response tidak valid (${response.status})`);
    }

    if (!response.ok) {
        const msg = json?.message || json?.error || `Error ${response.status}`;
        throw new Error(msg);
    }

    return json;
}

/**
 * apiGet — shorthand GET, return JSON langsung (field data sudah di-unwrap oleh apiFetch)
 * @param {string} endpoint - Path setelah /api/v1, misal: '/admin/exams'
 * @returns {Promise<object>}
 */
function apiGet(endpoint) {
    return apiFetch(endpoint, { method: 'GET' });
}

/**
 * apiPost — shorthand POST dengan JSON body
 * @param {string} endpoint
 * @param {object} body
 * @returns {Promise<object>}
 */
function apiPost(endpoint, body = {}) {
    return apiFetch(endpoint, {
        method: 'POST',
        body: JSON.stringify(body),
    });
}

/**
 * apiPut — shorthand PUT dengan JSON body
 * @param {string} endpoint
 * @param {object} body
 * @returns {Promise<object>}
 */
function apiPut(endpoint, body = {}) {
    return apiFetch(endpoint, {
        method: 'PUT',
        body: JSON.stringify(body),
    });
}

/**
 * apiDelete — shorthand DELETE
 * @param {string} endpoint
 * @returns {Promise<object>}
 */
function apiDelete(endpoint) {
    return apiFetch(endpoint, { method: 'DELETE' });
}
