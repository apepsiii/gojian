/**
 * CandyCBT — utils.js
 * Kumpulan helper umum: format tanggal, skor, debounce, toast, pagination.
 *
 * Dependensi: Toastr harus dimuat sebelum file ini untuk fungsi toast().
 */

// ─────────────────────────────────────────────
// FORMAT
// ─────────────────────────────────────────────

/**
 * Format tanggal ke format Indonesia: "12 Maret 2025, 09:00"
 * @param {string|Date} dateInput - ISO string atau Date object
 * @param {boolean} withTime - tampilkan jam (default: true)
 * @returns {string}
 */
function formatDate(dateInput, withTime = true) {
    if (!dateInput) return '-';
    const d = new Date(dateInput);
    if (isNaN(d.getTime())) return '-';

    const months = [
        'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
        'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember',
    ];

    const day   = d.getDate();
    const month = months[d.getMonth()];
    const year  = d.getFullYear();
    const date  = `${day} ${month} ${year}`;

    if (!withTime) return date;

    const hh = String(d.getHours()).padStart(2, '0');
    const mm = String(d.getMinutes()).padStart(2, '0');
    return `${date}, ${hh}:${mm}`;
}

/**
 * Format tanggal pendek: "12/03/2025"
 * @param {string|Date} dateInput
 * @returns {string}
 */
function formatDateShort(dateInput) {
    if (!dateInput) return '-';
    const d = new Date(dateInput);
    if (isNaN(d.getTime())) return '-';
    const dd = String(d.getDate()).padStart(2, '0');
    const mm = String(d.getMonth() + 1).padStart(2, '0');
    return `${dd}/${mm}/${d.getFullYear()}`;
}

/**
 * Format skor ke 2 desimal: 85.5 → "85.50"
 * @param {number|null} score
 * @returns {string}
 */
function formatScore(score) {
    if (score === null || score === undefined) return '-';
    return Number(score).toFixed(2);
}

/**
 * Format durasi detik ke HH:MM:SS
 * @param {number} totalSeconds
 * @returns {string}
 */
function formatDuration(totalSeconds) {
    if (!totalSeconds && totalSeconds !== 0) return '--:--:--';
    const h = Math.floor(totalSeconds / 3600);
    const m = Math.floor((totalSeconds % 3600) / 60);
    const s = Math.floor(totalSeconds % 60);
    return [h, m, s].map(v => String(v).padStart(2, '0')).join(':');
}

/**
 * Format ukuran file: 1500000 → "1.43 MB"
 * @param {number} bytes
 * @returns {string}
 */
function formatFileSize(bytes) {
    if (!bytes) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB'];
    let i = 0;
    let val = bytes;
    while (val >= 1024 && i < units.length - 1) {
        val /= 1024;
        i++;
    }
    return `${val.toFixed(2)} ${units[i]}`;
}

// ─────────────────────────────────────────────
// STATUS BADGE
// ─────────────────────────────────────────────

/**
 * Kembalikan HTML badge status ujian
 * @param {string} status - 'draft'|'active'|'closed'
 * @returns {string} HTML
 */
function examStatusBadge(status) {
    const map = {
        draft:  { label: 'Draft',  cls: 'badge-warning' },
        active: { label: 'Aktif',  cls: 'badge-success' },
        closed: { label: 'Selesai', cls: 'badge-danger'  },
    };
    const s = map[status] || { label: status, cls: 'badge-secondary' };
    return `<span class="badge light ${s.cls}">${s.label}</span>`;
}

/**
 * Kembalikan HTML badge status attempt siswa
 * @param {string} status - 'not_started'|'in_progress'|'submitted'|'expired'
 * @returns {string} HTML
 */
function attemptStatusBadge(status) {
    const map = {
        not_started: { label: 'Belum Mulai', cls: 'badge-secondary' },
        in_progress: { label: 'Berlangsung', cls: 'badge-primary'   },
        submitted:   { label: 'Selesai',     cls: 'badge-success'   },
        expired:     { label: 'Kadaluarsa',  cls: 'badge-danger'    },
    };
    const s = map[status] || { label: status, cls: 'badge-secondary' };
    return `<span class="badge light ${s.cls}">${s.label}</span>`;
}

// ─────────────────────────────────────────────
// TOAST
// ─────────────────────────────────────────────

/**
 * Tampilkan toast notifikasi menggunakan Toastr
 * @param {'success'|'error'|'warning'|'info'} type
 * @param {string} message
 * @param {string} [title]
 */
function toast(type, message, title = '') {
    if (typeof toastr === 'undefined') {
        // Fallback jika toastr belum dimuat
        console.warn('Toastr belum dimuat:', type, message);
        return;
    }

    toastr.options = {
        closeButton: true,
        progressBar: true,
        positionClass: 'toast-top-right',
        timeOut: 4000,
        extendedTimeOut: 1500,
    };

    toastr[type](message, title);
}

/** Shorthand toast */
const toastSuccess = (msg, title = 'Berhasil') => toast('success', msg, title);
const toastError   = (msg, title = 'Gagal')    => toast('error', msg, title);
const toastWarning = (msg, title = 'Perhatian') => toast('warning', msg, title);
const toastInfo    = (msg, title = 'Info')      => toast('info', msg, title);

// ─────────────────────────────────────────────
// UTILITAS LAIN
// ─────────────────────────────────────────────

/**
 * Debounce: tunda eksekusi fungsi sampai tidak dipanggil lagi selama `wait` ms
 * @param {Function} fn
 * @param {number} wait - milliseconds
 * @returns {Function}
 */
function debounce(fn, wait = 300) {
    let timer;
    return function (...args) {
        clearTimeout(timer);
        timer = setTimeout(() => fn.apply(this, args), wait);
    };
}

/**
 * Ambil nilai query string dari URL
 * @param {string} key
 * @returns {string|null}
 */
function getQueryParam(key) {
    return new URLSearchParams(window.location.search).get(key);
}

/**
 * Truncate teks panjang dengan elipsis
 * @param {string} text
 * @param {number} maxLen
 * @returns {string}
 */
function truncate(text, maxLen = 60) {
    if (!text) return '';
    return text.length > maxLen ? text.slice(0, maxLen) + '…' : text;
}

/**
 * Salin teks ke clipboard, tampilkan toast konfirmasi
 * @param {string} text
 */
async function copyToClipboard(text) {
    try {
        await navigator.clipboard.writeText(text);
        toastSuccess('Disalin ke clipboard');
    } catch {
        // Fallback
        const el = document.createElement('textarea');
        el.value = text;
        document.body.appendChild(el);
        el.select();
        document.execCommand('copy');
        document.body.removeChild(el);
        toastSuccess('Disalin ke clipboard');
    }
}

/**
 * Populate select element dengan opsi dari array
 * @param {HTMLSelectElement} selectEl
 * @param {Array<{id, name}>} items
 * @param {string} [placeholder]
 */
function populateSelect(selectEl, items, placeholder = '-- Pilih --') {
    selectEl.innerHTML = `<option value="">${placeholder}</option>`;
    items.forEach(item => {
        const opt = document.createElement('option');
        opt.value = item.id;
        opt.textContent = item.name;
        selectEl.appendChild(opt);
    });
}

/**
 * Konfirmasi hapus menggunakan SweetAlert2
 * @param {string} itemName - nama item yang akan dihapus
 * @returns {Promise<boolean>}
 */
async function confirmDelete(itemName = 'data ini') {
    if (typeof Swal === 'undefined') {
        return window.confirm(`Yakin ingin menghapus ${itemName}?`);
    }
    const result = await Swal.fire({
        title: 'Yakin menghapus?',
        text: `${itemName} akan dihapus permanen dan tidak bisa dikembalikan.`,
        icon: 'warning',
        showCancelButton: true,
        confirmButtonColor: '#d33',
        cancelButtonColor: '#6c757d',
        confirmButtonText: 'Ya, Hapus',
        cancelButtonText: 'Batal',
    });
    return result.isConfirmed;
}

/**
 * Escape karakter HTML untuk mencegah XSS saat render string dinamis
 * @param {any} str
 * @returns {string}
 */
function escHtml(str) {
    return String(str ?? '')
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#39;');
}

/**
 * Konfigurasi bahasa Indonesia standar untuk DataTables client-side
 * @returns {object}
 */
function dtLang() {
    return {
        search: 'Cari:',
        lengthMenu: 'Tampilkan _MENU_ data',
        info: '_START_–_END_ dari _TOTAL_',
        infoEmpty: '0 data',
        paginate: { previous: 'Prev', next: 'Next' },
        emptyTable: 'Belum ada data',
        zeroRecords: 'Tidak ada data yang cocok',
    };
}

/**
 * Toggle loading state pada tombol submit/simpan
 * @param {string} id
 * @param {boolean} isLoading
 * @param {string} [defaultHtml]
 */
function setBtnLoading(id, isLoading, defaultHtml) {
    const btn = document.getElementById(id);
    if (!btn) return;
    if (isLoading) {
        if (!btn.dataset.origHtml) btn.dataset.origHtml = btn.innerHTML;
        btn.disabled = true;
        btn.innerHTML = '<i class="fas fa-spinner fa-spin mr-1"></i> Menyimpan...';
    } else {
        btn.disabled = false;
        btn.innerHTML = defaultHtml || btn.dataset.origHtml || '<i class="fas fa-save mr-1"></i> Simpan';
    }
}
