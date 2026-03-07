/**
 * CandyCBT — datatables.js
 * Helper untuk inisialisasi DataTables dengan:
 *   - Authorization header otomatis
 *   - Server-side processing
 *   - Bahasa Indonesia
 *   - Tombol reload
 *
 * Dependensi: jQuery, DataTables, api.js, auth.js harus dimuat sebelum file ini.
 *
 * Penggunaan:
 *   const dt = initDataTable('#tableId', {
 *       endpoint: '/admin/exams',
 *       columns: [
 *           { data: 'title',      title: 'Judul' },
 *           { data: 'status',     title: 'Status', render: examStatusBadge },
 *           { data: 'created_at', title: 'Dibuat', render: (d) => formatDate(d) },
 *           { data: null, title: 'Aksi', orderable: false, render: renderActions },
 *       ],
 *   });
 */

const DT_LANGUAGE = {
    processing:     'Memproses...',
    search:         'Cari:',
    lengthMenu:     'Tampilkan _MENU_ data',
    info:           'Menampilkan _START_ sampai _END_ dari _TOTAL_ data',
    infoEmpty:      'Menampilkan 0 sampai 0 dari 0 data',
    infoFiltered:   '(difilter dari _MAX_ total data)',
    infoPostFix:    '',
    loadingRecords: 'Memuat data...',
    zeroRecords:    'Tidak ada data yang cocok',
    emptyTable:     'Belum ada data',
    paginate: {
        first:    'Pertama',
        previous: 'Sebelumnya',
        next:     'Berikutnya',
        last:     'Terakhir',
    },
    aria: {
        sortAscending:  ': aktifkan untuk urut naik',
        sortDescending: ': aktifkan untuk urut turun',
    },
};

/**
 * Inisialisasi DataTable dengan server-side processing via API
 *
 * @param {string} selector        - CSS selector tabel, misal '#myTable'
 * @param {object} config
 *   @param {string}   config.endpoint     - API path, misal '/admin/exams'
 *   @param {Array}    config.columns      - definisi kolom DataTables
 *   @param {object}   [config.extraParams]  - query params tambahan (statis)
 *   @param {Function} [config.getExtraParams] - fungsi yang return object params (dinamis)
 *   @param {number}   [config.pageLength]  - baris per halaman (default 10)
 *   @param {string}   [config.order]       - kolom default sort misal [[0,'asc']]
 * @returns {DataTables.Api} instance DataTable
 */
function initDataTable(selector, config) {
    const {
        endpoint,
        columns,
        extraParams     = {},
        getExtraParams  = null,
        pageLength      = 10,
        order           = [[0, 'asc']],
    } = config;

    const token = sessionStorage.getItem('access_token');

    return $(selector).DataTable({
        processing: true,
        serverSide: true,
        language:   DT_LANGUAGE,
        pageLength,
        order,
        dom: "<'flex flex-wrap justify-between items-center mb-4'lf>" +
             "<'overflow-x-auto't>" +
             "<'flex flex-wrap justify-between items-center mt-4'ip>",

        ajax: {
            url: `/api/v1${endpoint}`,
            type: 'GET',
            beforeSend(xhr) {
                // Selalu ambil token terbaru (mungkin sudah direfresh)
                const t = sessionStorage.getItem('access_token');
                if (t) xhr.setRequestHeader('Authorization', `Bearer ${t}`);
            },
            data(d) {
                // Map DataTables params ke format API kita
                const params = {
                    page:   Math.floor(d.start / d.length) + 1,
                    limit:  d.length,
                    search: d.search?.value || '',
                    sort:   d.order?.[0]?.dir === 'desc'
                        ? `${columns[d.order?.[0]?.column]?.data}:desc`
                        : `${columns[d.order?.[0]?.column]?.data}:asc`,
                };
                // Tambah extra params
                const extra = getExtraParams ? getExtraParams() : extraParams;
                return { ...params, ...extra };
            },
            dataSrc(json) {
                // Sesuaikan dengan format respons API: { data: [...], meta: { total } }
                if (json && json.data) {
                    // Update recordsTotal & recordsFiltered untuk paginasi
                    json.recordsTotal    = json.meta?.total || 0;
                    json.recordsFiltered = json.meta?.total || 0;
                    return json.data;
                }
                return [];
            },
            error(xhr) {
                if (xhr.status === 401) {
                    // Token habis saat DataTable refresh
                    localStorage.removeItem('refresh_token');
                    localStorage.removeItem('user_info');
                    sessionStorage.removeItem('access_token');
                    window.location.href = window.location.pathname.includes('/student/')
                        ? '/student/auth/login.html'
                        : '/backpanel/auth/login.html';
                }
            },
        },

        columns,

        // Tampilan kolom aksi tidak perlu urut
        columnDefs: [
            {
                targets:   '_all',
                className: 'align-middle',
            },
        ],
    });
}

/**
 * Reload DataTable tanpa reset paginasi
 * @param {DataTables.Api} dt
 */
function reloadTable(dt) {
    if (dt) dt.ajax.reload(null, false);
}

/**
 * Generate HTML tombol aksi standar (Edit + Hapus)
 * @param {string|number} id
 * @param {object} [options]
 *   @param {string} [options.editUrl]   - URL halaman edit, kalau ada
 *   @param {boolean} [options.noEdit]   - hilangkan tombol edit
 *   @param {boolean} [options.noDelete] - hilangkan tombol hapus
 *   @param {string} [options.detailUrl] - URL halaman detail
 * @returns {string} HTML
 */
function dtActionButtons(id, options = {}) {
    const { editUrl, noEdit, noDelete, detailUrl } = options;
    let html = '<div class="flex gap-2">';

    if (detailUrl) {
        html += `<a href="${detailUrl}?id=${id}" class="btn btn-xs btn-info" title="Detail">
                    <i class="fa fa-eye"></i>
                 </a>`;
    }

    if (!noEdit) {
        if (editUrl) {
            html += `<a href="${editUrl}?id=${id}" class="btn btn-xs btn-primary" title="Edit">
                        <i class="fa fa-pencil-alt"></i>
                     </a>`;
        } else {
            html += `<button class="btn btn-xs btn-primary btn-edit" data-id="${id}" title="Edit">
                        <i class="fa fa-pencil-alt"></i>
                     </button>`;
        }
    }

    if (!noDelete) {
        html += `<button class="btn btn-xs btn-danger btn-delete" data-id="${id}" title="Hapus">
                    <i class="fa fa-trash-alt"></i>
                 </button>`;
    }

    html += '</div>';
    return html;
}
