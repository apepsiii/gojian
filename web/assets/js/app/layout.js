/**
 * CandyCBT — layout.js
 * Shared backpanel shell (nav-header, top header, sidebar menu) agar tidak duplikasi
 * di setiap halaman HTML. Panggil renderBackpanelShell(title) sebelum deznav-init.js & custom.js.
 */

function renderBackpanelShell(pageTitle) {
    const mount = document.getElementById('bp-shell');
    if (!mount) return;

    const path = window.location.pathname;
    const menuSections = [
        { title: 'MENU UTAMA' },
        { href: '/backpanel/dashboard.html', icon: 'fas fa-home', label: 'Dashboard', match: '/backpanel/dashboard.html' },
        { title: 'MASTER DATA' },
        { href: '/backpanel/master/sessions.html', icon: 'fas fa-calendar-alt', label: 'Sesi', match: '/backpanel/master/sessions.html' },
        { href: '/backpanel/master/levels.html', icon: 'fas fa-layer-group', label: 'Level / Tingkat', match: '/backpanel/master/levels.html' },
        { href: '/backpanel/master/departments.html', icon: 'fas fa-briefcase', label: 'Jurusan', match: '/backpanel/master/departments.html' },
        { href: '/backpanel/master/classes.html', icon: 'fas fa-users', label: 'Kelas', match: '/backpanel/master/classes.html' },
        { href: '/backpanel/master/subjects.html', icon: 'fas fa-book', label: 'Mata Pelajaran', match: '/backpanel/master/subjects.html' },
        { href: '/backpanel/master/exam-types.html', icon: 'fas fa-file-alt', label: 'Tipe Ujian', match: '/backpanel/master/exam-types.html' },
        { title: 'MANAJEMEN' },
        { href: '/backpanel/users/index.html', icon: 'fas fa-user-cog', label: 'Pengguna', match: '/backpanel/users/', adminOnly: true },
        { href: '/backpanel/students/index.html', icon: 'fas fa-user-graduate', label: 'Siswa', match: '/backpanel/students/' },
        { title: 'UJIAN' },
        { href: '/backpanel/exam-banks/index.html', icon: 'fas fa-database', label: 'Bank Soal', match: ['/backpanel/exam-banks/', '/backpanel/questions/'] },
        { href: '/backpanel/exams/index.html', icon: 'fas fa-clipboard-list', label: 'Ujian', match: '/backpanel/exams/' },
        { href: '/backpanel/results/index.html', icon: 'fas fa-chart-bar', label: 'Hasil Ujian', match: '/backpanel/results/' },
        { title: 'KONTEN' },
        { href: '/backpanel/materials/index.html', icon: 'fas fa-book-open', label: 'Materi', match: '/backpanel/materials/' },
        { href: '/backpanel/assignments/index.html', icon: 'fas fa-tasks', label: 'Tugas', match: '/backpanel/assignments/' },
        { href: '/backpanel/audit-logs/index.html', icon: 'fas fa-history', label: 'Audit Log', match: '/backpanel/audit-logs/', adminOnly: true },
    ];

    const isMatch = (m) => Array.isArray(m) ? m.some(p => path.startsWith(p)) : path.startsWith(m);

    const menuHtml = menuSections.map(item => {
        if (item.title) return `<li class="menu-title">${item.title}</li>`;
        const active = isMatch(item.match);
        const liAttr = [
            active ? 'class="mm-active"' : '',
            item.adminOnly ? 'data-role-admin' : ''
        ].filter(Boolean).join(' ');
        const aCls = active ? ' class="mm-active"' : '';
        return `<li ${liAttr}><a href="${item.href}"${aCls}><div class="menu-icon"><i class="${item.icon}"></i></div><span class="nav-text">${item.label}</span></a></li>`;
    }).join('');

    mount.outerHTML = `
    <div class="nav-header">
        <a href="/backpanel/dashboard.html" class="brand-logo">
            <span class="brand-title font-bold text-lg">CandyCBT</span>
        </a>
        <div class="nav-control">
            <div class="hamburger"><span class="line"></span><span class="line"></span><span class="line"></span></div>
        </div>
    </div>

    <div class="header">
        <div class="header-content">
            <nav class="navbar navbar-expand">
                <div class="navbar-collapse justify-between">
                    <div class="header-left">
                        <div class="dashboard_bar text-white font-semibold text-xl">${pageTitle}</div>
                    </div>
                    <ul class="navbar-nav header-right flex flex-row h-full">
                        <li class="nav-item pl-4 flex justify-center relative">
                            <div class="dropdown header-profile2">
                                <a data-dz-dropdown="DzProfileDropdown" class="dz-dropdown nav-link relative p-2 leading-none block duration-500" href="javascript:void(0);">
                                    <div class="header-info2 flex items-center">
                                        <div class="header-media mr-[7px] h-[1.875rem] w-[1.875rem] bg-primary-light rounded-full flex items-center justify-center text-primary text-xs font-bold">
                                            <span id="user-avatar">US</span>
                                        </div>
                                        <div class="header-info text-white max-sm:hidden">
                                            <h6 class="text-xs mb-0.5 font-semibold text-white leading-none" id="user-name">Loading...</h6>
                                            <p class="text-xs leading-none text-[#E1E1E1] mb-0" id="user-role">—</p>
                                        </div>
                                    </div>
                                </a>
                                <div id="DzProfileDropdown" class="dz-dropdown-menu dropdown-menu-end bg-white dark:bg-[#242424] absolute rounded-es-md rounded-ee-md w-[220px] right-0 top-full z-9 shadow-[0_0_3.125rem_0_rgba(82,63,105,0.15)] py-2 hidden">
                                    <div class="card border-0 mb-0">
                                        <div class="card-footer py-1 px-0">
                                            <a href="javascript:void(0);" onclick="logout()" class="dropdown-item py-2 px-4 text-[13px] text-danger">Keluar</a>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </li>
                    </ul>
                </div>
            </nav>
        </div>
    </div>

    <div class="deznav">
        <div class="deznav-scroll">
            <ul class="metismenu" id="menu">${menuHtml}</ul>
        </div>
    </div>`;
}
