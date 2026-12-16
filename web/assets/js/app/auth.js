/**
 * CandyCBT — auth.js
 * Manajemen autentikasi: login, logout, cek sesi, info user, guard role.
 *
 * Dependensi: api.js harus dimuat sebelum file ini.
 *
 * Storage:
 *   sessionStorage: access_token
 *   localStorage  : refresh_token, user_info (JSON)
 */

/**
 * Simpan semua data autentikasi ke storage
 * @param {object} data - Response dari POST /auth/login atau /auth/refresh
 *   { access_token, refresh_token, user: { id, name, username, role, email } }
 */
function saveAuth(data) {
    sessionStorage.setItem('access_token', data.access_token);
    localStorage.setItem('refresh_token', data.refresh_token);
    localStorage.setItem('user_info', JSON.stringify(data.user));
}

/**
 * Hapus semua data autentikasi dari storage
 */
function clearAuth() {
    sessionStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
    localStorage.removeItem('user_info');
}

/**
 * Ambil info user dari localStorage
 * @returns {{ id, name, username, role, email } | null}
 */
function getUser() {
    const raw = localStorage.getItem('user_info');
    if (!raw) return null;
    try {
        return JSON.parse(raw);
    } catch {
        return null;
    }
}

/**
 * Alias untuk getUser() agar kompatibel dengan pemanggilan lama/baru
 */
function getUserInfo() {
    return getUser();
}

/**
 * Cek apakah user sudah login (token ada di sessionStorage)
 * @returns {boolean}
 */
function isLoggedIn() {
    return !!sessionStorage.getItem('access_token');
}

/**
 * Guard: pastikan user sudah login.
 * Jika belum, redirect ke halaman login yang sesuai.
 * Panggil di awal setiap halaman protected.
 *
 * @param {string[]} [allowedRoles] - opsional, jika diisi cek juga role
 */
function checkAuth(allowedRoles = []) {
    if (!isLoggedIn()) {
        const isStudent = window.location.pathname.includes('/student/');
        window.location.href = isStudent
            ? '/student/auth/login.html'
            : '/backpanel/auth/login.html';
        return;
    }

    if (allowedRoles.length > 0) {
        const user = getUser();
        if (!user || !allowedRoles.includes(user.role)) {
            // Role tidak diizinkan
            alert('Anda tidak memiliki akses ke halaman ini.');
            window.history.back();
        }
    }
}

/**
 * Guard khusus: hanya admin
 * Panggil di halaman yang hanya boleh diakses admin
 */
function requireAdmin() {
    checkAuth(['admin']);
}

/**
 * Guard khusus: admin atau teacher
 * Panggil di halaman backpanel umum
 */
function requireStaff() {
    checkAuth(['admin', 'teacher']);
}

/**
 * Guard khusus: hanya siswa
 */
function requireStudent() {
    checkAuth(['student']);
}

/**
 * Login user
 * @param {string} username
 * @param {string} password
 * @returns {Promise<{user, redirectUrl}>}
 * @throws {Error} jika login gagal
 */
async function login(username, password) {
    const json = await apiFetch('/auth/login', {
        method: 'POST',
        body: JSON.stringify({ username, password }),
    });

    const { access_token, refresh_token, user } = json.data;
    saveAuth({ access_token, refresh_token, user });

    // Tentukan redirect berdasarkan role
    let redirectUrl;
    switch (user.role) {
        case 'admin':
        case 'teacher':
            redirectUrl = '/backpanel/dashboard.html';
            break;
        case 'student':
            redirectUrl = '/student/dashboard.html';
            break;
        default:
            redirectUrl = '/backpanel/dashboard.html';
    }

    return { user, redirectUrl };
}

/**
 * Logout: hapus storage dan redirect ke login
 */
async function logout() {
    // Opsional: hit endpoint logout di backend jika ada
    try {
        await apiFetch('/auth/logout', { method: 'POST' });
    } catch {
        // Abaikan error, tetap lakukan logout lokal
    } finally {
        clearAuth();
        const isStudent = window.location.pathname.includes('/student/');
        window.location.href = isStudent
            ? '/student/auth/login.html'
            : '/backpanel/auth/login.html';
    }
}

/**
 * Render info user di UI (nama + role badge di header)
 * Dipanggil di setiap halaman setelah checkAuth()
 */
function renderUserInfo() {
    const user = getUser();
    if (!user) return;

    const displayName = user.display_name || user.name || user.username || 'User';

    // Nama di header
    const nameEl = document.getElementById('user-name');
    if (nameEl) nameEl.textContent = displayName;

    // Avatar inisial
    const avatarEl = document.getElementById('user-avatar');
    if (avatarEl) {
        const parts = displayName.trim().split(/\s+/);
        avatarEl.textContent = parts.length >= 2
            ? (parts[0][0] + parts[1][0]).toUpperCase()
            : displayName.slice(0, 2).toUpperCase();
    }

    // Role badge
    const roleEl = document.getElementById('user-role');
    if (roleEl) {
        const roleLabels = { admin: 'Administrator', teacher: 'Guru', proctor: 'Pengawas', student: 'Siswa' };
        roleEl.textContent = roleLabels[user.role] || user.role;
    }

    // Sembunyikan menu Users jika bukan admin
    if (user.role !== 'admin') {
        document.querySelectorAll('[data-role-admin], [data-role="admin"]').forEach(el => {
            el.style.display = 'none';
        });
    }
}
