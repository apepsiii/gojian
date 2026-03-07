/**
 * CandyCBT — uploader.js
 * Helper upload file ke endpoint POST /upload.
 * Return: { file_url, file_name, file_size, mime_type }
 *
 * Dependensi: api.js (apiFetchForm), utils.js (formatFileSize, toastError)
 *
 * Penggunaan:
 *   // 1. Bind file input
 *   bindFilePreview('#inputFile', '#previewArea');
 *
 *   // 2. Upload saat submit form
 *   const result = await uploadFile(fileInput.files[0]);
 *   // result.file_url → simpan ke field hidden, kirim ke API
 */

const UPLOAD_ENDPOINT   = '/upload';
const MAX_FILE_SIZE_MB  = 10;
const ALLOWED_MIME_TYPES = [
    'application/pdf',
    'application/msword',
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
    'application/vnd.ms-excel',
    'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
    'application/vnd.ms-powerpoint',
    'application/vnd.openxmlformats-officedocument.presentationml.presentation',
    'image/jpeg',
    'image/png',
    'image/gif',
    'video/mp4',
    'text/csv',
];

/**
 * Validasi file sebelum upload
 * @param {File} file
 * @param {string[]} [allowedTypes] - override ALLOWED_MIME_TYPES
 * @param {number}   [maxSizeMB]    - override MAX_FILE_SIZE_MB
 * @returns {{ valid: boolean, error?: string }}
 */
function validateFile(file, allowedTypes = ALLOWED_MIME_TYPES, maxSizeMB = MAX_FILE_SIZE_MB) {
    if (!file) return { valid: false, error: 'Tidak ada file dipilih.' };

    const sizeMB = file.size / 1024 / 1024;
    if (sizeMB > maxSizeMB) {
        return { valid: false, error: `Ukuran file maksimal ${maxSizeMB} MB. File Anda: ${sizeMB.toFixed(2)} MB.` };
    }

    if (allowedTypes.length > 0 && !allowedTypes.includes(file.type)) {
        return { valid: false, error: `Tipe file tidak didukung: ${file.type || 'tidak diketahui'}.` };
    }

    return { valid: true };
}

/**
 * Upload file ke server
 * @param {File} file
 * @param {Function} [onProgress] - callback(percent: number) — jika ingin progress bar
 * @returns {Promise<{ file_url, file_name, file_size, mime_type }>}
 * @throws {Error} jika validasi atau upload gagal
 */
async function uploadFile(file, onProgress = null) {
    const validation = validateFile(file);
    if (!validation.valid) {
        throw new Error(validation.error);
    }

    const formData = new FormData();
    formData.append('file', file);

    // Jika ingin progress bar, gunakan XMLHttpRequest
    if (onProgress) {
        return await uploadWithProgress(formData, onProgress);
    }

    const json = await apiFetchForm(UPLOAD_ENDPOINT, formData);
    return json.data;
}

/**
 * Upload dengan progress bar via XHR
 * @private
 */
function uploadWithProgress(formData, onProgress) {
    return new Promise((resolve, reject) => {
        const token = sessionStorage.getItem('access_token');
        const xhr   = new XMLHttpRequest();

        xhr.open('POST', `/api/v1${UPLOAD_ENDPOINT}`);
        if (token) xhr.setRequestHeader('Authorization', `Bearer ${token}`);

        xhr.upload.onprogress = (e) => {
            if (e.lengthComputable) {
                onProgress(Math.round((e.loaded / e.total) * 100));
            }
        };

        xhr.onload = () => {
            try {
                const json = JSON.parse(xhr.responseText);
                if (xhr.status >= 200 && xhr.status < 300) {
                    resolve(json.data);
                } else {
                    reject(new Error(json.message || `Upload gagal (${xhr.status})`));
                }
            } catch {
                reject(new Error('Response server tidak valid.'));
            }
        };

        xhr.onerror = () => reject(new Error('Koneksi gagal saat upload.'));
        xhr.send(formData);
    });
}

/**
 * Bind file input untuk menampilkan preview info file (nama + ukuran)
 * @param {string} inputSelector  - CSS selector input[type=file]
 * @param {string} previewSelector - CSS selector elemen preview
 * @param {object} [options]
 *   @param {string[]} [options.allowedTypes]
 *   @param {number}   [options.maxSizeMB]
 */
function bindFilePreview(inputSelector, previewSelector, options = {}) {
    const input   = document.querySelector(inputSelector);
    const preview = document.querySelector(previewSelector);
    if (!input || !preview) return;

    input.addEventListener('change', () => {
        const file = input.files[0];
        if (!file) {
            preview.innerHTML = '';
            return;
        }

        const validation = validateFile(file, options.allowedTypes, options.maxSizeMB);
        if (!validation.valid) {
            preview.innerHTML = `<p class="text-danger text-sm mt-1"><i class="fa fa-times-circle"></i> ${validation.error}</p>`;
            input.value = '';
            return;
        }

        const sizeStr = formatFileSize ? formatFileSize(file.size) : `${(file.size / 1024).toFixed(1)} KB`;
        preview.innerHTML = `
            <div class="flex items-center gap-2 mt-2 text-sm text-body-color">
                <i class="fa fa-file text-primary"></i>
                <span class="font-medium">${file.name}</span>
                <span class="text-muted">(${sizeStr})</span>
            </div>
        `;
    });
}

/**
 * Upload CSV khusus — validasi tipe file hanya CSV
 * @param {File} file
 * @returns {Promise<{ file_url, file_name, file_size, mime_type }>}
 */
async function uploadCSV(file) {
    const csvTypes = ['text/csv', 'application/vnd.ms-excel', 'text/plain'];
    const validation = validateFile(file, csvTypes, 5);
    if (!validation.valid) throw new Error(validation.error);

    const formData = new FormData();
    formData.append('file', file);

    const json = await apiFetchForm(UPLOAD_ENDPOINT, formData);
    return json.data;
}
