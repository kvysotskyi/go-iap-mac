// IAP Tunnel Manager - Frontend JavaScript

// Windows logo (2012) — https://commons.wikimedia.org/wiki/File:Windows_logo_-_2012.svg
const WINDOWS_LOGO_SVG = `<svg class="os-icon-svg os-icon-windows" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 88 88" aria-hidden="true"><path fill="currentColor" d="M0 12.402l35.687-4.86.016 34.423-35.67.203zm35.67 33.529l.028 34.453L.028 75.48.026 45.7zm4.326-39.025L87.314 0v41.527l-47.318.376zm47.329 39.349l-.011 41.34-47.318-6.678-.066-34.739z"/></svg>`;

// State
const state = {
    connections: [],        // Saved connections (formerly favorites)
    selectedConnection: null,
    tunnels: [],           // All tunnels
    selectedTunnel: null,  // Currently selected tunnel for the connection
    projects: [],
    vms: [],
    windowsAppInstalled: false,
    freeRDPInstalled: false,
    // New connection form state
    newConnection: {
        name: '',
        project: null,
        vm: null
    },
    isStartingTunnel: false,
    currentView: 'new', // 'new', 'details', 'empty'
    pendingRestartNotification: false // Flag to show restart notification after password modal closes
};

// DOM Elements
const elements = {
    // Auth
    authBanner: document.getElementById('auth-status'),
    authMessage: document.querySelector('.auth-message'),
    authBtn: document.getElementById('auth-btn'),
    authBtnText: document.querySelector('.auth-btn-text'),
    authBtnSpinner: document.querySelector('.auth-btn-spinner'),
    installGcloudBtn: document.getElementById('install-gcloud-btn'),
    checkGcloudBtn: document.getElementById('check-gcloud-btn'),
    // Windows App
    windowsAppBanner: document.getElementById('windows-app-status'),
    windowsAppMessage: document.querySelector('.warning-message'),
    freerdpBanner: document.getElementById('freerdp-status'),
    // Top bar
    connectionStatus: document.getElementById('connection-status'),
    openWindowsAppBtn: document.getElementById('open-windows-app-btn'),
    // Connections panel
    connectionsSearch: document.getElementById('connections-search'),
    connectionsList: document.getElementById('connections-list'),
    newConnectionBtn: document.getElementById('new-connection-btn'),
    // Views
    connectionDetailsView: document.getElementById('connection-details-view'),
    newConnectionView: document.getElementById('new-connection-view'),
    emptyStateView: document.getElementById('empty-state-view'),
    // Details view
    connectionName: document.getElementById('connection-name'),
    connectionStatusBadge: document.getElementById('connection-status-badge'),
    menuBtn: document.getElementById('menu-btn'),
    overflowMenu: document.getElementById('overflow-menu'),
    menuCreateBookmark: document.getElementById('menu-create-bookmark'),
    menuGeneratePassword: document.getElementById('menu-generate-password'),
    menuSetSSHUser: document.getElementById('menu-set-ssh-user'),
    menuInstallSSHPubkey: document.getElementById('menu-install-ssh-pubkey'),
    menuGenerateSSHKey: document.getElementById('menu-generate-ssh-key'),
    menuDeleteConnection: document.getElementById('menu-delete-connection'),
    detailProject: document.getElementById('detail-project'),
    detailVm: document.getElementById('detail-vm'),
    detailZone: document.getElementById('detail-zone'),
    detailAddress: document.getElementById('detail-address'),
    startTunnelBtn: document.getElementById('start-tunnel-btn'),
    connectFreeRDPBtn: document.getElementById('connect-freerdp-btn'),
    openSshBtn: document.getElementById('open-ssh-btn'),
    stopTunnelBtn: document.getElementById('stop-tunnel-btn'),
    copyAddressBtn: document.getElementById('copy-address-btn'),
    detailActionsWindows: document.getElementById('detail-actions-windows'),
    detailActionsLinux: document.getElementById('detail-actions-linux'),
    overflowMenuWindows: document.getElementById('overflow-menu-windows'),
    overflowMenuLinux: document.getElementById('overflow-menu-linux'),
    detailUsernameLabel: document.getElementById('detail-username-label'),
    copyLogsBtn: document.getElementById('copy-logs-btn'),
    clearLogsBtn: document.getElementById('clear-logs-btn'),
    // Panel footer buttons
    stopAllBtn: document.getElementById('stop-all-btn'),
    logsContainer: document.getElementById('logs-container'),
    // New connection view
    newConnectionTitle: document.getElementById('new-connection-title'),
    projectSearch: document.getElementById('project-search'),
    projectsList: document.getElementById('projects-list'),
    vmSearch: document.getElementById('vm-search'),
    vmsList: document.getElementById('vms-list'),
    summaryProject: document.getElementById('summary-project'),
    summaryVm: document.getElementById('summary-vm'),
    summaryZone: document.getElementById('summary-zone'),
    sshUsernameGroup: document.getElementById('ssh-username-group'),
    sshUsernameInput: document.getElementById('ssh-username-input'),
    cancelConnectionBtn: document.getElementById('cancel-connection-btn'),
    saveConnectionBtn: document.getElementById('save-connection-btn'),
    // Password modals
    passwordModal: document.getElementById('password-modal'),
    passwordModalClose: document.getElementById('password-modal-close'),
    passwordUsername: document.getElementById('password-username'),
    passwordSaveKeychain: document.getElementById('password-save-keychain'),
    passwordUpdateBookmark: document.getElementById('password-update-bookmark'),
    bookmarkWarning: document.getElementById('bookmark-warning'),
    passwordCancelBtn: document.getElementById('password-cancel-btn'),
    passwordGenerateBtn: document.getElementById('password-generate-btn'),
    passwordResultModal: document.getElementById('password-result-modal'),
    resultUsername: document.getElementById('result-username'),
    resultPassword: document.getElementById('result-password'),
    resultKeychain: document.getElementById('result-keychain'),
    resultBookmark: document.getElementById('result-bookmark'),
    togglePasswordBtn: document.getElementById('toggle-password-btn'),
    passwordDoneBtn: document.getElementById('password-done-btn'),
    loadingModal: document.getElementById('loading-modal'),
    loadingMessage: document.getElementById('loading-message'),
    // Confirm modal
    confirmModal: document.getElementById('confirm-modal'),
    confirmTitle: document.getElementById('confirm-title'),
    confirmMessage: document.getElementById('confirm-message'),
    confirmCancelBtn: document.getElementById('confirm-cancel-btn'),
    confirmOkBtn: document.getElementById('confirm-ok-btn'),
    // Info modal
    infoModal: document.getElementById('info-modal'),
    infoTitle: document.getElementById('info-title'),
    infoMessage: document.getElementById('info-message'),
    infoOkBtn: document.getElementById('info-ok-btn'),
    // Bookmark modal
    bookmarkModal: document.getElementById('bookmark-modal'),
    bookmarkModalClose: document.getElementById('bookmark-modal-close'),
    bookmarkAddress: document.getElementById('bookmark-address'),
    bookmarkWithPassword: document.getElementById('bookmark-with-password'),
    bookmarkPasswordOptions: document.getElementById('bookmark-password-options'),
    bookmarkUsername: document.getElementById('bookmark-username'),
    bookmarkSaveKeychain: document.getElementById('bookmark-save-keychain'),
    bookmarkCancelBtn: document.getElementById('bookmark-cancel-btn'),
    bookmarkCreateBtn: document.getElementById('bookmark-create-btn'),
    sshUserModal: document.getElementById('ssh-user-modal'),
    sshUserModalClose: document.getElementById('ssh-user-modal-close'),
    sshUserModalInput: document.getElementById('ssh-user-modal-input'),
    sshUserCancelBtn: document.getElementById('ssh-user-cancel-btn'),
    sshUserSaveBtn: document.getElementById('ssh-user-save-btn'),
    sshPubkeyModal: document.getElementById('ssh-pubkey-modal'),
    sshPubkeyModalClose: document.getElementById('ssh-pubkey-modal-close'),
    sshPubkeyCancelBtn: document.getElementById('ssh-pubkey-cancel-btn'),
    sshPubkeyInstallBtn: document.getElementById('ssh-pubkey-install-btn'),
    sshPubkeyUsername: document.getElementById('ssh-pubkey-username'),
    sshPubkeyInput: document.getElementById('ssh-pubkey-input'),
    sshGenerateKeyModal: document.getElementById('ssh-generate-key-modal'),
    sshGenerateKeyModalClose: document.getElementById('ssh-generate-key-modal-close'),
    sshGenerateKeyCancelBtn: document.getElementById('ssh-generate-key-cancel-btn'),
    sshGenerateKeyRunBtn: document.getElementById('ssh-generate-key-run-btn'),
    sshGenerateKeyUsername: document.getElementById('ssh-generate-key-username'),
    sshKeyResultModal: document.getElementById('ssh-key-result-modal'),
    sshKeyResultModalClose: document.getElementById('ssh-key-result-modal-close'),
    sshKeyResultDoneBtn: document.getElementById('ssh-key-result-done-btn'),
    sshKeyResultTitle: document.getElementById('ssh-key-result-title'),
    sshKeyResultIntro: document.getElementById('ssh-key-result-intro'),
    sshKeyResultUserRow: document.getElementById('ssh-key-result-user-row'),
    sshKeyResultUsername: document.getElementById('ssh-key-result-username'),
    sshKeyResultPublineWrap: document.getElementById('ssh-key-result-publine-wrap'),
    sshKeyResultPubline: document.getElementById('ssh-key-result-publine'),
    sshKeyResultPrivpathRow: document.getElementById('ssh-key-result-privpath-row'),
    sshKeyResultPrivpath: document.getElementById('ssh-key-result-privpath'),
    sshKeyResultPubpathRow: document.getElementById('ssh-key-result-pubpath-row'),
    sshKeyResultPubpath: document.getElementById('ssh-key-result-pubpath'),
    sshKeyResultWarning: document.getElementById('ssh-key-result-warning'),
    // App footer (gcloud)
    footerGoogleAccount: document.getElementById('footer-google-account'),
    footerGoogleSignIn: document.getElementById('footer-google-signin'),
    footerGoogleSignOut: document.getElementById('footer-google-signout')
};

// Confirm modal state
let confirmResolve = null;

function isLinuxConnection(conn) {
    return conn && conn.platform === 'linux';
}

// Initialize
async function init() {
    await checkAuth();
    await checkWindowsApp();
    await checkFreeRDP();
    await loadConnections();
    await loadProjects();
    await loadTunnels();
    setupEventListeners();
    startStatusPolling();
    
    // Show appropriate view
    if (state.connections.length === 0) {
        showView('new');
    } else {
        showView('empty');
    }
}

// ==================== Authentication ====================

function updateFooterAuthUI(authResult, gcloudInfo) {
    const acc = elements.footerGoogleAccount;
    const signIn = elements.footerGoogleSignIn;
    const signOut = elements.footerGoogleSignOut;
    if (!acc || !signIn || !signOut) {
        return;
    }

    const gFound = gcloudInfo && gcloudInfo.found;

    if (authResult.authenticated) {
        acc.textContent = authResult.email || 'ADC active (no active gcloud account)';
        signIn.textContent = 'Switch account…';
        signIn.classList.remove('hidden');
        signIn.disabled = !gFound;
        signOut.classList.remove('hidden');
        signOut.disabled = !gFound;
    } else {
        acc.textContent = 'Application default credentials off';
        signIn.textContent = 'Sign in…';
        signIn.classList.remove('hidden');
        signIn.disabled = !gFound;
        signOut.classList.add('hidden');
    }
}

async function checkAuth() {
    try {
        // Check authentication first (ADC can work without gcloud being in PATH)
        const result = await window.go.main.App.CheckAuth();
        const gcloudInfo = await window.go.main.App.FindGcloud();
        updateFooterAuthUI(result, gcloudInfo);

        if (!result.authenticated) {
            if (!gcloudInfo.found) {
                showGcloudMissing();
            } else {
                showAuthError(result.error);
            }
            elements.connectionStatus.classList.add('disconnected');
            return false;
        } else {
            hideAuthError();
            elements.connectionStatus.classList.remove('disconnected');
            return true;
        }
    } catch (error) {
        updateFooterAuthUI({ authenticated: false, email: '' }, { found: false });
        showAuthError('Failed to check authentication: ' + error.message);
        elements.connectionStatus.classList.add('disconnected');
        return false;
    }
}

function showGcloudMissing() {
    elements.authBanner.classList.remove('hidden');
    elements.authBanner.classList.remove('authenticating');
    elements.authMessage.textContent = 'Google Cloud CLI (gcloud) not found. Please install it to continue.';
    
    // Show install and check buttons, hide auth button
    elements.installGcloudBtn.classList.remove('hidden');
    elements.checkGcloudBtn.classList.remove('hidden');
    elements.authBtn.classList.add('hidden');
}

function showAuthError(message) {
    elements.authBanner.classList.remove('hidden');
    elements.authBanner.classList.remove('authenticating');
    elements.authMessage.textContent = message;
    
    // Show auth button, hide install buttons
    elements.installGcloudBtn.classList.add('hidden');
    elements.checkGcloudBtn.classList.add('hidden');
    elements.authBtn.classList.remove('hidden');
    resetAuthButton();
}

function hideAuthError() {
    elements.authBanner.classList.add('hidden');
    elements.authBanner.classList.remove('authenticating');
    
    // Hide all buttons
    elements.installGcloudBtn.classList.add('hidden');
    elements.checkGcloudBtn.classList.add('hidden');
    elements.authBtn.classList.add('hidden');
    resetAuthButton();
}

function resetAuthButton() {
    elements.authBtn.disabled = false;
    elements.authBtnText.textContent = 'Authenticate';
    elements.authBtnSpinner.classList.add('hidden');
}

async function runAuthentication() {
    elements.authBtn.disabled = true;
    elements.authBtnText.textContent = 'Authenticating...';
    elements.authBtnSpinner.classList.remove('hidden');
    elements.authBanner.classList.add('authenticating');
    elements.authMessage.textContent = 'Opening browser for Google authentication...';
    
    try {
        const result = await window.go.main.App.RunADCLogin();
        if (result.status === 'success') {
            hideAuthError();
            showToast('Successfully authenticated', 'success');
            await checkAuth();
            await loadProjects();
        } else {
            showAuthError(result.message);
            const g = await window.go.main.App.FindGcloud();
            const r = await window.go.main.App.CheckAuth();
            updateFooterAuthUI(r, g);
        }
    } catch (error) {
        showAuthError('Authentication error: ' + error.message);
        try {
            const g = await window.go.main.App.FindGcloud();
            const r = await window.go.main.App.CheckAuth();
            updateFooterAuthUI(r, g);
        } catch (_) { /* ignore */ }
    }
}

async function runADCLoginFromFooter() {
    showToast('Opening gcloud auth application-default login…', 'info');
    try {
        const result = await window.go.main.App.RunADCLogin();
        if (result.status === 'success') {
            hideAuthError();
            showToast('Successfully authenticated', 'success');
            await checkAuth();
            await loadProjects();
        } else {
            showToast(result.message, 'error');
            await checkAuth();
        }
    } catch (error) {
        showToast('Authentication error: ' + error.message, 'error');
        await checkAuth();
    }
}

async function runADCRevokeFromFooter() {
    const confirmed = await showConfirm(
        'Sign out',
        'Run gcloud auth application-default revoke? This removes Application Default Credentials from this machine.'
    );
    if (!confirmed) {
        return;
    }
    try {
        const result = await window.go.main.App.RunADCRevoke();
        if (result.status === 'success') {
            showToast(result.message, 'success');
        } else {
            showToast(result.message, 'error');
        }
        await checkAuth();
        await loadProjects();
    } catch (error) {
        showToast('Revoke failed: ' + error.message, 'error');
        await checkAuth();
    }
}

async function openGcloudInstallPage() {
    try {
        await window.go.main.App.OpenGcloudInstallPage();
        showToast('Opening Google Cloud SDK installation page...', 'info');
    } catch (error) {
        showToast('Failed to open browser: ' + error.message, 'error');
    }
}

async function recheckGcloud() {
    elements.checkGcloudBtn.disabled = true;
    elements.checkGcloudBtn.textContent = 'Checking...';
    
    try {
        const gcloudInfo = await window.go.main.App.FindGcloud();
        if (gcloudInfo.found) {
            showToast('Google Cloud CLI found!', 'success');
            // Now check auth status
            await checkAuth();
        } else {
            showToast('Google Cloud CLI still not found', 'error');
        }
    } catch (error) {
        showToast('Failed to check: ' + error.message, 'error');
    } finally {
        elements.checkGcloudBtn.disabled = false;
        elements.checkGcloudBtn.textContent = 'Check Again';
    }
}

// ==================== Windows App ====================

async function checkWindowsApp() {
    try {
        const result = await window.go.main.App.CheckWindowsApp();
        state.windowsAppInstalled = result.installed;
        
        if (!result.installed) {
            elements.windowsAppBanner.classList.remove('hidden');
        } else {
            elements.windowsAppBanner.classList.add('hidden');
        }
    } catch (error) {
        state.windowsAppInstalled = false;
    }
    updateButtons();
}

async function openWindowsApp() {
    if (!state.windowsAppInstalled) {
        showToast('Windows App is not installed', 'error');
        return;
    }
    try {
        await window.go.main.App.OpenWindowsApp();
        showToast('Opening Windows App...', 'success');
    } catch (error) {
        showToast('Failed to open Windows App: ' + error.message, 'error');
    }
}

// ==================== FreeRDP ====================

async function checkFreeRDP() {
    try {
        const result = await window.go.main.App.CheckFreeRDP();
        state.freeRDPInstalled = result.installed;
        
        if (!result.installed) {
            elements.freerdpBanner.classList.remove('hidden');
        } else {
            elements.freerdpBanner.classList.add('hidden');
        }
    } catch (error) {
        state.freeRDPInstalled = false;
    }
    updateButtons();
}

// ==================== Connections (Saved) ====================

async function loadConnections() {
    try {
        const favorites = await window.go.main.App.GetFavorites();
        state.connections = (favorites || []).map(f => {
            const platform = f.platform === 'linux' ? 'linux' : 'windows';
            const defaultPort = platform === 'linux' ? 22 : 3389;
            return {
                id: f.id,
                name: f.displayName,
                projectId: f.projectId,
                projectName: f.projectName,
                vmName: f.instanceName,
                zone: f.zone,
                platform,
                remotePort: f.remotePort || defaultPort,
                localPort: f.localPort || 0,
                username: f.username || '',
                hasBookmark: f.hasBookmark || false,
                bookmarkHasCreds: f.bookmarkHasCreds || false,
                sshIdentityPath: f.sshIdentityPath || ''
            };
        });
        renderConnectionsList();
    } catch (error) {
        console.error('Failed to load connections:', error);
        state.connections = [];
    }
}

function getFilteredConnections() {
    const q = (elements.connectionsSearch?.value || '').trim().toLowerCase();
    if (!q) {
        return state.connections;
    }
    return state.connections.filter((conn) => {
        const hay = [
            conn.name,
            conn.vmName,
            conn.projectId,
            conn.projectName || '',
            conn.zone,
            conn.platform || ''
        ]
            .join(' ')
            .toLowerCase();
        return hay.includes(q);
    });
}

function connectionProjectLabel(conn) {
    const name = (conn.projectName || '').trim();
    const id = (conn.projectId || '').trim();
    if (name && id && name !== id) {
        return `${name} (${id})`;
    }
    return name || id || '—';
}

function renderConnectionsList() {
    if (elements.connectionsSearch) {
        elements.connectionsSearch.disabled = state.connections.length === 0;
    }

    if (state.connections.length === 0) {
        elements.connectionsList.innerHTML = '<div class="connections-empty">No saved connections yet</div>';
        return;
    }

    const filtered = getFilteredConnections();

    if (filtered.length === 0) {
        elements.connectionsList.innerHTML =
            '<div class="connections-empty">No matching connections</div>';
        return;
    }

    elements.connectionsList.innerHTML = filtered
        .map((conn) => {
            const isSelected = state.selectedConnection?.id === conn.id;
            const tunnelsForConn = getConnectionTunnels(conn);
            const hasRunning = tunnelsForConn.some(
                (t) => t.status === 'running' || t.status === 'starting'
            );
            const statusClass = hasRunning
                ? tunnelsForConn.some((t) => t.status === 'running')
                    ? 'running'
                    : 'starting'
                : '';
            const titleBits = [conn.zone];
            if (conn.name && conn.name !== conn.vmName) {
                titleBits.unshift(`Saved as: ${conn.name}`);
            }
            const rowTitle = escapeHtml(titleBits.filter(Boolean).join(' · '));
            const linux = isLinuxConnection(conn);
            const osLabel = linux ? 'Linux' : 'Windows';
            const osInner = linux ? '🐧' : WINDOWS_LOGO_SVG;
            const osExtraClass = linux ? 'connection-item-os-emoji' : 'connection-item-os-windows';

            return `
            <div class="connection-item ${isSelected ? 'selected' : ''}" data-connection-id="${conn.id}" title="${rowTitle}">
                <div class="connection-item-name">
                    <span class="connection-item-status ${statusClass}"></span>
                    <span class="connection-item-os ${osExtraClass}" title="${osLabel}">${osInner}</span>
                    <span class="connection-item-title">${escapeHtml(conn.vmName)}</span>
                </div>
                <div class="connection-item-details">${escapeHtml(connectionProjectLabel(conn))}</div>
            </div>
        `;
        })
        .join('');

    // Add click handlers
    elements.connectionsList.querySelectorAll('.connection-item').forEach((item) => {
        item.addEventListener('click', () => selectConnection(item.dataset.connectionId));
    });
}

function selectConnection(connectionId) {
    const conn = state.connections.find(c => c.id === connectionId);
    if (!conn) return;
    
    state.selectedConnection = conn;
    state.selectedTunnel = null;
    
    // Update details view
    elements.connectionName.textContent = conn.name;
    elements.detailProject.textContent = conn.projectId;
    elements.detailVm.textContent = conn.vmName;
    elements.detailZone.textContent = conn.zone;
    
    // Update fixed address (always show the connection's port)
    elements.detailAddress.textContent = `localhost:${conn.localPort}`;
    
    const detailPlatform = document.getElementById('detail-platform');
    if (detailPlatform) {
        detailPlatform.textContent = isLinuxConnection(conn) ? 'Linux (SSH)' : 'Windows (RDP)';
    }

    if (elements.detailUsernameLabel) {
        elements.detailUsernameLabel.textContent = isLinuxConnection(conn) ? 'SSH user:' : 'Windows user:';
    }

    // Update username
    const detailUsername = document.getElementById('detail-username');
    if (detailUsername) {
        detailUsername.textContent = conn.username || (isLinuxConnection(conn) ? '(macOS login name)' : '-');
    }

    const sshIdRow = document.getElementById('detail-ssh-identity-row');
    const sshIdEl = document.getElementById('detail-ssh-identity');
    if (sshIdRow && sshIdEl) {
        if (isLinuxConnection(conn)) {
            sshIdRow.classList.remove('hidden');
            const p = conn.sshIdentityPath || '';
            sshIdEl.textContent = p ? p : 'Default (~/.ssh / ssh-agent)';
            sshIdEl.title = p;
        } else {
            sshIdRow.classList.add('hidden');
        }
    }

    const bookmarkRow = document.getElementById('detail-bookmark-row');
    if (bookmarkRow) {
        bookmarkRow.classList.toggle('hidden', isLinuxConnection(conn));
    }

    // Update bookmark status
    updateBookmarkStatusDisplay(conn);
    
    // Update tunnel status (running/stopped)
    updateConnectionStatus();
    
    // Show details view
    showView('details');
    renderConnectionsList();
    updateButtons();
}

function updateBookmarkStatusDisplay(conn) {
    const detailBookmark = document.getElementById('detail-bookmark');
    if (!detailBookmark) return;

    if (isLinuxConnection(conn)) {
        detailBookmark.textContent = '';
        return;
    }

    if (!conn.hasBookmark) {
        detailBookmark.innerHTML = '<span class="status-icon">-</span> No bookmark';
        detailBookmark.className = 'info-value bookmark-status no-bookmark';
    } else if (conn.bookmarkHasCreds) {
        detailBookmark.innerHTML = '<span class="status-icon">🔖</span> With credentials';
        detailBookmark.className = 'info-value bookmark-status has-creds';
    } else {
        detailBookmark.innerHTML = '<span class="status-icon">🔖</span> Without credentials';
        detailBookmark.className = 'info-value bookmark-status has-bookmark';
    }
}

function getConnectionTunnels(conn) {
    if (!conn) return [];
    return state.tunnels.filter(t => 
        t.projectId === conn.projectId && 
        t.vmName === conn.vmName && 
        t.zone === conn.zone
    );
}

function getActiveConnectionTunnel(conn) {
    const tunnels = getConnectionTunnels(conn);
    // Return the most recently started running tunnel
    const running = tunnels.filter(t => t.status === 'running');
    if (running.length > 0) {
        return running.sort((a, b) => new Date(b.startedAt) - new Date(a.startedAt))[0];
    }
    const starting = tunnels.filter(t => t.status === 'starting');
    if (starting.length > 0) {
        return starting[0];
    }
    return null;
}

function updateConnectionStatus() {
    if (!state.selectedConnection) return;
    
    const tunnels = getConnectionTunnels(state.selectedConnection);
    const activeTunnel = getActiveConnectionTunnel(state.selectedConnection);
    
    // Update status badge only (address is fixed per connection)
    if (activeTunnel) {
        if (activeTunnel.status === 'running') {
            elements.connectionStatusBadge.textContent = 'Running';
            elements.connectionStatusBadge.className = 'connection-status-badge running';
        } else {
            elements.connectionStatusBadge.textContent = 'Starting';
            elements.connectionStatusBadge.className = 'connection-status-badge starting';
        }
    } else {
        elements.connectionStatusBadge.textContent = 'Stopped';
        elements.connectionStatusBadge.className = 'connection-status-badge';
    }
    
    // Update logs for active tunnel
    if (activeTunnel) {
        state.selectedTunnel = activeTunnel;
        updateLogsUI(activeTunnel);
    } else if (state.selectedTunnel) {
        const updated = tunnels.find(t => t.id === state.selectedTunnel.id);
        if (updated) {
            updateLogsUI(updated);
        }
    }
}

// ==================== New Connection ====================

function showNewConnectionForm() {
    state.newConnection = { project: null, vm: null };
    elements.projectSearch.value = '';
    elements.summaryProject.textContent = '-';
    elements.summaryVm.textContent = '-';
    elements.summaryZone.textContent = '-';
    if (elements.sshUsernameInput) {
        elements.sshUsernameInput.value = '';
    }
    if (elements.sshUsernameGroup) {
        elements.sshUsernameGroup.classList.add('hidden');
    }
    elements.vmSearch.disabled = true;
    elements.vmSearch.value = '';
    elements.vmsList.innerHTML = '<div class="placeholder">Select a project first</div>';
    elements.newConnectionTitle.textContent = 'New Connection';
    
    // Re-render projects to clear selection
    renderProjects(state.projects);
    
    showView('new');
    updateButtons();
}

function cancelNewConnection() {
    if (state.connections.length > 0) {
        if (state.selectedConnection) {
            showView('details');
        } else {
            showView('empty');
        }
    } else {
        showView('empty');
    }
}

async function saveConnection() {
    if (!state.newConnection.project || !state.newConnection.vm) {
        showToast('Please select a project and VM', 'error');
        return;
    }
    
    const vm = state.newConnection.vm;
    const platform = vm.isWindows ? 'windows' : 'linux';
    const remotePort = vm.isWindows ? 3389 : 22;
    const sshUser = elements.sshUsernameInput?.value?.trim() || '';

    // Check if connection already exists
    const existingConn = state.connections.find(c => 
        c.projectId === state.newConnection.project.id &&
        c.vmName === state.newConnection.vm.name &&
        c.zone === state.newConnection.vm.zone
    );
    if (existingConn) {
        showToast('This connection already exists', 'error');
        return;
    }
    
    // Generate name: VM name (like before with favorites)
    const name = state.newConnection.vm.name;
    
    try {
        await window.go.main.App.AddFavorite(
            name,
            state.newConnection.project.id,
            state.newConnection.project.name,
            state.newConnection.vm.name,
            state.newConnection.vm.zone,
            remotePort,
            0,
            platform,
            sshUser
        );
        
        await loadConnections();
        
        // Select the new connection
        const newConn = state.connections.find(c => 
            c.projectId === state.newConnection.project.id &&
            c.vmName === state.newConnection.vm.name &&
            c.zone === state.newConnection.vm.zone
        );
        if (newConn) {
            selectConnection(newConn.id);
        }
        
        showToast('Connection saved', 'success');
    } catch (error) {
        const errorMsg = error?.message || String(error) || 'Unknown error';
        showToast('Failed to save connection: ' + errorMsg, 'error');
    }
}

async function deleteConnection() {
    hideOverflowMenu();
    
    if (!state.selectedConnection) {
        showToast('No connection selected', 'error');
        return;
    }
    
    const hasBookmark = state.selectedConnection.hasBookmark && !isLinuxConnection(state.selectedConnection);
    const confirmMessage = hasBookmark
        ? `Are you sure you want to delete "${state.selectedConnection.name}"? This will also delete the Windows App bookmark. This cannot be undone.`
        : `Are you sure you want to delete "${state.selectedConnection.name}"? This cannot be undone.`;
    
    const confirmed = await showConfirm('Delete Connection', confirmMessage);
    
    if (!confirmed) return;
    
    try {
        // Delete Windows App bookmark first if it exists
        if (state.selectedConnection.hasBookmark && state.windowsAppInstalled && !isLinuxConnection(state.selectedConnection)) {
            try {
                await window.go.main.App.DeleteWindowsAppBookmark(state.selectedConnection.id);
            } catch (e) {
                console.error('Failed to delete bookmark:', e);
                // Continue with connection deletion even if bookmark deletion fails
            }
        }
        
        // Delete the connection
        await window.go.main.App.RemoveFavorite(state.selectedConnection.id);
        await loadConnections();
        state.selectedConnection = null;
        
        if (state.connections.length > 0) {
            showView('empty');
        } else {
            showView('new');
        }
        
        showToast('Connection deleted', 'success');
    } catch (error) {
        const errorMsg = error?.message || String(error) || 'Unknown error';
        showToast('Failed to delete connection: ' + errorMsg, 'error');
    }
}

// Custom confirm dialog (replaces native confirm which doesn't work in Wails)
function showConfirm(title, message) {
    return new Promise((resolve) => {
        confirmResolve = resolve;
        elements.confirmTitle.textContent = title;
        elements.confirmMessage.textContent = message;
        elements.confirmModal.classList.remove('hidden');
    });
}

function hideConfirm(result) {
    elements.confirmModal.classList.add('hidden');
    if (confirmResolve) {
        confirmResolve(result);
        confirmResolve = null;
    }
}

// Show info modal (for notifications)
function showInfoModal(title, message) {
    elements.infoTitle.textContent = title;
    elements.infoMessage.textContent = message;
    elements.infoModal.classList.remove('hidden');
}

function hideInfoModal() {
    elements.infoModal.classList.add('hidden');
}

// ==================== Projects & VMs ====================

async function loadProjects(filter = '') {
    elements.projectsList.innerHTML = '<div class="loading">Loading projects...</div>';
    
    try {
        const projects = await window.go.main.App.ListProjects(filter);
        state.projects = projects || [];
        renderProjects(state.projects);
    } catch (error) {
        elements.projectsList.innerHTML = `<div class="error-message">Failed to load: ${error.message}</div>`;
    }
}

function renderProjects(projects) {
    if (!projects || projects.length === 0) {
        elements.projectsList.innerHTML = '<div class="placeholder">No projects found</div>';
        return;
    }
    
    elements.projectsList.innerHTML = projects.map(p => `
        <div class="list-item ${state.newConnection.project?.id === p.id ? 'selected' : ''}" 
             data-project-id="${p.id}" data-project-name="${escapeHtml(p.name)}">
            <div class="list-item-title">${escapeHtml(p.name)}</div>
            <div class="list-item-subtitle">${escapeHtml(p.id)}</div>
        </div>
    `).join('');
    
    elements.projectsList.querySelectorAll('.list-item').forEach(item => {
        item.addEventListener('click', () => selectProject(item.dataset.projectId, item.dataset.projectName));
    });
}

async function selectProject(projectId, projectName) {
    state.newConnection.project = { id: projectId, name: projectName };
    state.newConnection.vm = null;
    
    elements.summaryProject.textContent = projectId;
    elements.summaryVm.textContent = '-';
    elements.summaryZone.textContent = '-';
    elements.vmSearch.disabled = false;
    elements.vmSearch.value = '';
    
    renderProjects(state.projects);
    await loadVMs(projectId);
    updateButtons();
}

async function loadVMs(projectId, filter = '') {
    elements.vmsList.innerHTML = '<div class="loading">Loading VMs...</div>';
    
    try {
        const vms = await window.go.main.App.ListVMs(projectId, filter);
        state.vms = vms || [];
        renderVMs(state.vms);
    } catch (error) {
        elements.vmsList.innerHTML = `<div class="error-message">Failed to load: ${error.message}</div>`;
    }
}

function renderVMs(vms) {
    if (!vms || vms.length === 0) {
        elements.vmsList.innerHTML = '<div class="placeholder">No VMs found</div>';
        return;
    }
    
    elements.vmsList.innerHTML = vms.map(vm => {
        const isSelected = state.newConnection.vm?.name === vm.name && state.newConnection.vm?.zone === vm.zone;
        const statusClass = (vm.status || 'unknown').toLowerCase();
        const osInner = vm.isWindows ? WINDOWS_LOGO_SVG : '🐧';
        const osClass = vm.isWindows ? 'os-windows' : 'os-linux';
        const osWrapClass = vm.isWindows ? 'os-icon os-icon-windows-wrap' : 'os-icon os-icon-emoji-wrap';
        return `
            <div class="list-item ${isSelected ? 'selected' : ''} ${osClass}" 
                 data-vm-name="${vm.name}" 
                 data-vm-zone="${vm.zone}" 
                 data-vm-status="${vm.status}"
                 data-vm-machine-type="${vm.machineType || ''}"
                 data-vm-is-windows="${vm.isWindows}">
                <div class="list-item-title">
                    <span class="${osWrapClass}">${osInner}</span>
                    ${escapeHtml(vm.name)}
                    <span class="vm-status ${statusClass}">${vm.status || 'UNKNOWN'}</span>
                </div>
                <div class="list-item-subtitle">
                    ${escapeHtml(vm.zone)} • ${escapeHtml(vm.machineType || 'unknown')}
                </div>
            </div>
        `;
    }).join('');
    
    elements.vmsList.querySelectorAll('.list-item').forEach(item => {
        item.addEventListener('click', () => selectVM(
            item.dataset.vmName, 
            item.dataset.vmZone, 
            item.dataset.vmStatus,
            item.dataset.vmMachineType,
            item.dataset.vmIsWindows === 'true'
        ));
    });
}

function selectVM(vmName, vmZone, vmStatus, machineType, isWindows) {
    state.newConnection.vm = { 
        name: vmName, 
        zone: vmZone, 
        status: vmStatus,
        machineType: machineType,
        isWindows: isWindows
    };
    
    elements.summaryVm.textContent = vmName;
    elements.summaryZone.textContent = vmZone;

    if (elements.sshUsernameGroup) {
        elements.sshUsernameGroup.classList.toggle('hidden', isWindows);
    }

    renderVMs(state.vms);
    updateButtons();
}

// ==================== Tunnels ====================

async function loadTunnels() {
    try {
        const tunnels = await window.go.main.App.GetTunnels();
        state.tunnels = tunnels || [];
        
        if (state.selectedConnection) {
            updateConnectionStatus();
        }
        renderConnectionsList();
    } catch (error) {
        console.error('Failed to load tunnels:', error);
    }
}

async function startTunnel() {
    if (!state.selectedConnection || state.isStartingTunnel) return;
    
    state.isStartingTunnel = true;
    elements.startTunnelBtn.disabled = true;
    elements.startTunnelBtn.textContent = 'Starting...';
    
    try {
        // Use the connection's fixed port
        const tunnel = await window.go.main.App.StartTunnelForConnection(state.selectedConnection.id);
        
        state.tunnels.unshift(tunnel);
        state.selectedTunnel = tunnel;
        updateConnectionStatus();
        renderConnectionsList();
        showToast(`Tunnel started on port ${tunnel.localPort}`, 'success');
    } catch (error) {
        const errorMsg = error?.message || String(error) || 'Unknown error';
        showToast('Failed to start tunnel: ' + errorMsg, 'error');
    } finally {
        state.isStartingTunnel = false;
        elements.startTunnelBtn.textContent = 'Start Tunnel';
        updateButtons();
    }
}

async function connectWithFreeRDP() {
    if (!state.selectedConnection || state.isStartingTunnel || isLinuxConnection(state.selectedConnection)) {
        return;
    }

    const activeTunnel = getActiveConnectionTunnel(state.selectedConnection);
    
    // If tunnel is already running, just launch FreeRDP
    if (activeTunnel && activeTunnel.status === 'running') {
        try {
            await window.go.main.App.LaunchFreeRDP(state.selectedConnection.id);
            showToast('Launching FreeRDP...', 'info');
        } catch (error) {
            showToast('Failed to launch FreeRDP: ' + error.message, 'error');
            // If FreeRDP fails to start, we should stop the tunnel as well
            await stopTunnel();
        }
        return;
    }

    // Otherwise start tunnel first, then launch
    state.isStartingTunnel = true;
    elements.connectFreeRDPBtn.disabled = true;
    elements.connectFreeRDPBtn.textContent = 'Connecting...';

    try {
        const tunnel = await window.go.main.App.StartTunnelForConnection(state.selectedConnection.id);
        state.tunnels.unshift(tunnel);
        state.selectedTunnel = tunnel;
        updateConnectionStatus();
        renderConnectionsList();
        showToast(`Tunnel started on port ${tunnel.localPort}`, 'success');

        // Wait a moment for tunnel to be ready
        setTimeout(async () => {
            try {
                await window.go.main.App.LaunchFreeRDP(state.selectedConnection.id);
                showToast('Launching FreeRDP...', 'info');
            } catch (rdpError) {
                showToast('Failed to launch FreeRDP: ' + rdpError.message, 'error');
                // CLOSE TUNNEL if FreeRDP fails
                await stopTunnel();
            }
        }, 500);
    } catch (error) {
        const errorMsg = error?.message || String(error) || 'Unknown error';
        showToast('Failed to start tunnel: ' + errorMsg, 'error');
    } finally {
        state.isStartingTunnel = false;
        elements.connectFreeRDPBtn.textContent = 'Connect (FreeRDP)';
        updateButtons();
    }
}

async function stopTunnel() {
    if (!state.selectedConnection) return;
    
    const activeTunnel = getActiveConnectionTunnel(state.selectedConnection);
    if (!activeTunnel) return;
    
    elements.stopTunnelBtn.disabled = true;
    elements.stopTunnelBtn.textContent = 'Stopping...';
    
    try {
        await window.go.main.App.StopTunnel(activeTunnel.id);
        
        const idx = state.tunnels.findIndex(t => t.id === activeTunnel.id);
        if (idx >= 0) {
            state.tunnels[idx].status = 'stopped';
        }
        
        updateConnectionStatus();
        renderConnectionsList();
        showToast('Tunnel stopped', 'success');
    } catch (error) {
        showToast('Failed to stop tunnel: ' + error.message, 'error');
    } finally {
        elements.stopTunnelBtn.textContent = 'Stop Tunnel';
        updateButtons();
    }
}

async function stopAllTunnels() {
    const activeTunnels = state.tunnels.filter(t => t.status === 'running' || t.status === 'starting');
    if (activeTunnels.length === 0) {
        showToast('No active tunnels to stop', 'info');
        return;
    }
    
    elements.stopAllBtn.disabled = true;
    elements.stopAllBtn.textContent = 'Stopping...';
    
    try {
        const count = await window.go.main.App.StopAllTunnels();
        await loadTunnels();
        showToast(`Stopped ${count} tunnel(s)`, 'success');
    } catch (error) {
        showToast('Failed to stop tunnels: ' + error.message, 'error');
    } finally {
        elements.stopAllBtn.textContent = 'Stop All';
        updateButtons();
    }
}


function copyAddress() {
    if (!state.selectedConnection) return;
    
    // Always use the connection's fixed port
    const address = `localhost:${state.selectedConnection.localPort}`;
    navigator.clipboard.writeText(address).then(() => {
        showToast(`Copied: ${address}`, 'success');
    }).catch(() => {
        showToast('Failed to copy address', 'error');
    });
}

async function launchSSHSession() {
    if (!state.selectedConnection || !isLinuxConnection(state.selectedConnection) || state.isStartingTunnel) {
        return;
    }

    const activeTunnel = getActiveConnectionTunnel(state.selectedConnection);

    if (activeTunnel && activeTunnel.status === 'running') {
        try {
            await window.go.main.App.LaunchSSHInTerminal(state.selectedConnection.id);
            showToast('Opening Terminal…', 'info');
        } catch (error) {
            showToast(error?.message || String(error), 'error');
        }
        return;
    }

    state.isStartingTunnel = true;
    elements.openSshBtn.disabled = true;
    elements.openSshBtn.textContent = 'Connecting…';

    try {
        const tunnel = await window.go.main.App.StartTunnelForConnection(state.selectedConnection.id);
        state.tunnels.unshift(tunnel);
        state.selectedTunnel = tunnel;
        updateConnectionStatus();
        renderConnectionsList();
        showToast(`Tunnel started on port ${tunnel.localPort}`, 'success');

        setTimeout(async () => {
            try {
                await window.go.main.App.LaunchSSHInTerminal(state.selectedConnection.id);
                showToast('Opening Terminal…', 'info');
            } catch (e) {
                showToast(e?.message || String(e), 'error');
                await stopTunnel();
            }
        }, 500);
    } catch (error) {
        const errorMsg = error?.message || String(error) || 'Unknown error';
        showToast('Failed to start tunnel: ' + errorMsg, 'error');
    } finally {
        state.isStartingTunnel = false;
        elements.openSshBtn.textContent = 'SSH in Terminal';
        updateButtons();
    }
}

function copyLogs() {
    const container = elements.logsContainer;
    const entries = container.querySelectorAll('.log-entry');
    if (entries.length === 0) {
        showToast('No logs to copy', 'info');
        return;
    }

    const text = Array.from(entries).map(el => el.textContent).join('\n');
    navigator.clipboard.writeText(text).then(() => {
        showToast('Logs copied to clipboard', 'success');
    }).catch(() => {
        showToast('Failed to copy logs', 'error');
    });
}

// ==================== Menu Actions ====================

function showSSHUserModal() {
    if (!state.selectedConnection || !isLinuxConnection(state.selectedConnection)) return;
    hideOverflowMenu();
    if (elements.sshUserModalInput) {
        elements.sshUserModalInput.value = state.selectedConnection.username || '';
    }
    if (elements.sshUserModal) {
        elements.sshUserModal.classList.remove('hidden');
    }
}

function hideSSHUserModal() {
    if (elements.sshUserModal) {
        elements.sshUserModal.classList.add('hidden');
    }
}

async function saveSSHUsernameFromModal() {
    if (!state.selectedConnection) return;
    const u = elements.sshUserModalInput?.value?.trim() ?? '';
    try {
        await window.go.main.App.SetConnectionUsername(state.selectedConnection.id, u);
        state.selectedConnection.username = u;
        const idx = state.connections.findIndex(c => c.id === state.selectedConnection.id);
        if (idx >= 0) {
            state.connections[idx].username = u;
        }
        const detailUsername = document.getElementById('detail-username');
        if (detailUsername) {
            detailUsername.textContent = u || '(macOS login name)';
        }
        hideSSHUserModal();
        showToast('SSH username saved', 'success');
    } catch (e) {
        showToast(e?.message || String(e), 'error');
    }
}

function showInstallSSHPubkeyModal() {
    if (!state.selectedConnection || !isLinuxConnection(state.selectedConnection)) return;
    hideOverflowMenu();
    if (elements.sshPubkeyUsername) {
        elements.sshPubkeyUsername.value = state.selectedConnection.username || '';
    }
    if (elements.sshPubkeyInput) {
        elements.sshPubkeyInput.value = '';
    }
    if (elements.sshPubkeyModal) {
        elements.sshPubkeyModal.classList.remove('hidden');
    }
}

function hideInstallSSHPubkeyModal() {
    if (elements.sshPubkeyModal) {
        elements.sshPubkeyModal.classList.add('hidden');
    }
}

async function executeInstallSSHPubkey() {
    if (!state.selectedConnection) return;
    const username = elements.sshPubkeyUsername?.value?.trim() ?? '';
    const publicKey = elements.sshPubkeyInput?.value ?? '';
    if (!username) {
        showToast('Enter the Linux username on the VM', 'error');
        return;
    }
    if (!publicKey.trim()) {
        showToast('Paste your SSH public key', 'error');
        return;
    }
    hideInstallSSHPubkeyModal();
    showLoadingModal('Installing SSH public key on the VM...');
    try {
        const result = await window.go.main.App.InstallSSHPublicKeyOnInstance(
            state.selectedConnection.id,
            username,
            publicKey
        );
        hideLoadingModal();
        if (result.success) {
            showSSHKeyResultModal(result, 'install');
            try {
                await window.go.main.App.SetConnectionUsername(state.selectedConnection.id, username);
                state.selectedConnection.username = username;
                const idx = state.connections.findIndex(c => c.id === state.selectedConnection.id);
                if (idx >= 0) {
                    state.connections[idx].username = username;
                }
                const detailUsername = document.getElementById('detail-username');
                if (detailUsername) {
                    detailUsername.textContent = username || '(macOS login name)';
                }
            } catch (e) {
                showToast('Key installed on the VM, but saving the username on this connection failed: ' + (e?.message || String(e)), 'error');
            }
        } else {
            showToast(result.error || 'Could not install public key', 'error');
        }
    } catch (e) {
        hideLoadingModal();
        showToast(e?.message || String(e), 'error');
    }
}

function showGenerateSSHKeyModal() {
    if (!state.selectedConnection || !isLinuxConnection(state.selectedConnection)) return;
    hideOverflowMenu();
    if (elements.sshGenerateKeyUsername) {
        elements.sshGenerateKeyUsername.value = state.selectedConnection.username || '';
    }
    if (elements.sshGenerateKeyModal) {
        elements.sshGenerateKeyModal.classList.remove('hidden');
    }
}

function hideGenerateSSHKeyModal() {
    if (elements.sshGenerateKeyModal) {
        elements.sshGenerateKeyModal.classList.add('hidden');
    }
}

async function executeGenerateSSHKeyPair() {
    if (!state.selectedConnection) return;
    const username = elements.sshGenerateKeyUsername?.value?.trim() ?? '';
    if (!username) {
        showToast('Enter the Linux username on the VM', 'error');
        return;
    }
    hideGenerateSSHKeyModal();
    showLoadingModal('Generating SSH key pair and installing public key...');
    try {
        const result = await window.go.main.App.GenerateInstallSSHKeyPair(
            state.selectedConnection.id,
            username
        );
        hideLoadingModal();
        if (result.success) {
            showSSHKeyResultModal(result, 'generate');
            const privPath = result.privateKeyPath || '';
            state.selectedConnection.sshIdentityPath = privPath;
            const connIdx = state.connections.findIndex(c => c.id === state.selectedConnection.id);
            if (connIdx >= 0) {
                state.connections[connIdx].sshIdentityPath = privPath;
            }
            const sshIdEl = document.getElementById('detail-ssh-identity');
            if (sshIdEl) {
                sshIdEl.textContent = privPath || 'Default (~/.ssh / ssh-agent)';
                sshIdEl.title = privPath;
            }
            try {
                await window.go.main.App.SetConnectionUsername(state.selectedConnection.id, username);
                state.selectedConnection.username = username;
                const idx = state.connections.findIndex(c => c.id === state.selectedConnection.id);
                if (idx >= 0) {
                    state.connections[idx].username = username;
                }
                const detailUsername = document.getElementById('detail-username');
                if (detailUsername) {
                    detailUsername.textContent = username || '(macOS login name)';
                }
            } catch (e) {
                showToast('Keys created, but saving the username on this connection failed: ' + (e?.message || String(e)), 'error');
            }
        } else {
            showToast(result.error || 'Could not generate or install key', 'error');
        }
    } catch (e) {
        hideLoadingModal();
        showToast(e?.message || String(e), 'error');
    }
}

function showSSHKeyResultModal(result, mode) {
    const isGen = mode === 'generate';
    if (elements.sshKeyResultTitle) {
        elements.sshKeyResultTitle.textContent = isGen
            ? 'SSH key pair created'
            : 'SSH public key installed';
    }
    if (elements.sshKeyResultIntro) {
        elements.sshKeyResultIntro.textContent = isGen
            ? 'Use the private key file when connecting over SSH (for example with ssh -i). The public key was added to the VM metadata.'
            : 'The public key was added to this VM’s ssh-keys metadata for the user below.';
    }
    const user = result.linuxUsername || '';
    if (elements.sshKeyResultUsername) {
        elements.sshKeyResultUsername.textContent = user || '—';
    }
    if (elements.sshKeyResultUserRow) {
        elements.sshKeyResultUserRow.classList.toggle('hidden', !user);
    }
    const line = result.publicKeyLine || '';
    if (elements.sshKeyResultPubline) {
        elements.sshKeyResultPubline.textContent = line;
    }
    if (elements.sshKeyResultPublineWrap) {
        elements.sshKeyResultPublineWrap.classList.toggle('hidden', !line);
    }
    const priv = result.privateKeyPath || '';
    const pubPath = result.publicKeyPath || '';
    if (elements.sshKeyResultPrivpath) {
        elements.sshKeyResultPrivpath.textContent = priv || '—';
    }
    if (elements.sshKeyResultPubpath) {
        elements.sshKeyResultPubpath.textContent = pubPath || '—';
    }
    if (elements.sshKeyResultPrivpathRow) {
        elements.sshKeyResultPrivpathRow.classList.toggle('hidden', !priv);
    }
    if (elements.sshKeyResultPubpathRow) {
        elements.sshKeyResultPubpathRow.classList.toggle('hidden', !pubPath);
    }
    if (elements.sshKeyResultWarning) {
        elements.sshKeyResultWarning.classList.toggle('hidden', !isGen);
    }
    if (elements.sshKeyResultModal) {
        elements.sshKeyResultModal.classList.remove('hidden');
    }
}

function hideSSHKeyResultModal() {
    if (elements.sshKeyResultModal) {
        elements.sshKeyResultModal.classList.add('hidden');
    }
}

function createWindowsAppBookmark() {
    if (!state.selectedConnection || !state.windowsAppInstalled || isLinuxConnection(state.selectedConnection)) return;
    hideOverflowMenu();
    showBookmarkModal();
}

// ==================== Bookmark Modal ====================

function showBookmarkModal() {
    if (!state.selectedConnection) return;
    
    // Set the address
    elements.bookmarkAddress.textContent = `localhost:${state.selectedConnection.localPort}`;
    
    // Reset form
    elements.bookmarkWithPassword.checked = false;
    elements.bookmarkPasswordOptions.classList.add('hidden');
    elements.bookmarkUsername.value = state.selectedConnection.username || 'Administrator';
    elements.bookmarkSaveKeychain.checked = true;
    
    elements.bookmarkModal.classList.remove('hidden');
}

function hideBookmarkModal() {
    elements.bookmarkModal.classList.add('hidden');
}

async function executeBookmarkCreation() {
    if (!state.selectedConnection) return;
    
    const withPassword = elements.bookmarkWithPassword.checked;
    const port = state.selectedConnection.localPort;
    
    hideBookmarkModal();
    
    if (withPassword) {
        // Generate password and create bookmark with credentials
        const username = elements.bookmarkUsername.value.trim() || 'Administrator';
        const saveToKeychain = elements.bookmarkSaveKeychain.checked;
        
        showLoadingModal('Generating Windows password...\nThis may take up to 90 seconds.');
        
        try {
            const result = await window.go.main.App.GenerateWindowsPassword({
                connectionId: state.selectedConnection.id,
                username: username,
                saveToKeychain: saveToKeychain,
                updateBookmark: true // Always update bookmark since that's the purpose
            });
            
            hideLoadingModal();
            
            if (result.success) {
                // Store password temporarily for display
                generatedPassword = result.password;
                
                // Update connection state
                state.selectedConnection.username = result.username;
                state.selectedConnection.hasBookmark = true;
                state.selectedConnection.bookmarkHasCreds = result.bookmarkUpdated;
                
                // Update the connection in the list
                const connIndex = state.connections.findIndex(c => c.id === state.selectedConnection.id);
                if (connIndex >= 0) {
                    state.connections[connIndex].username = result.username;
                    state.connections[connIndex].hasBookmark = true;
                    state.connections[connIndex].bookmarkHasCreds = result.bookmarkUpdated;
                }
                
                // Update UI
                const detailUsername = document.getElementById('detail-username');
                if (detailUsername) {
                    detailUsername.textContent = result.username;
                }
                updateBookmarkStatusDisplay(state.selectedConnection);
                
                // Show result modal
                showPasswordResultModal(result);
                
                // Store flag to show restart notification after password modal is closed
                if (result.bookmarkUpdated) {
                    state.pendingRestartNotification = true;
                }
            } else {
                showToast('Failed to generate password: ' + result.error, 'error');
            }
        } catch (error) {
            hideLoadingModal();
            const errorMsg = error?.message || String(error) || 'Unknown error';
            showToast('Failed to generate password: ' + errorMsg, 'error');
        }
    } else {
        // Create bookmark without credentials
        try {
            const result = await window.go.main.App.CreateWindowsAppBookmark(
                state.selectedConnection.projectId,
                state.selectedConnection.vmName,
                state.selectedConnection.zone,
                port
            );
            
            if (result.success) {
                // Update connection state (bookmark without credentials)
                state.selectedConnection.hasBookmark = true;
                
                // Update the connection in the list
                const connIndex = state.connections.findIndex(c => c.id === state.selectedConnection.id);
                if (connIndex >= 0) {
                    state.connections[connIndex].hasBookmark = true;
                }
                
                // Update bookmark status in backend
                try {
                    await window.go.main.App.UpdateConnectionBookmarkStatus(
                        state.selectedConnection.id,
                        true,
                        false // no credentials
                    );
                } catch (e) {
                    console.error('Failed to update bookmark status:', e);
                }
                
                updateBookmarkStatusDisplay(state.selectedConnection);
                showToast('Windows App bookmark created', 'success');
                
                // Show restart notification
                showInfoModal(
                    'Bookmark Created',
                    'Windows App bookmark has been created. Please restart Windows App for the new bookmark to appear in the list. This is a known limitation when creating bookmarks from the command line.'
                );
            } else {
                showToast('Failed to create bookmark: ' + result.error, 'error');
            }
        } catch (error) {
            const errorMsg = error?.message || String(error) || 'Unknown error';
            showToast('Failed to create bookmark: ' + errorMsg, 'error');
        }
    }
}

// ==================== Password Generation ====================

let generatedPassword = ''; // Temporary storage for the generated password

function showPasswordModal() {
    if (!state.selectedConnection) return;
    
    hideOverflowMenu();
    
    // Pre-fill username from connection or default to Administrator
    elements.passwordUsername.value = state.selectedConnection.username || 'Administrator';
    
    // Reset checkboxes
    elements.passwordSaveKeychain.checked = true;
    elements.passwordUpdateBookmark.checked = state.windowsAppInstalled;
    
    // Handle Windows App availability
    if (!state.windowsAppInstalled) {
        elements.passwordUpdateBookmark.disabled = true;
        elements.passwordUpdateBookmark.checked = false;
        elements.bookmarkWarning.classList.remove('hidden');
    } else {
        elements.passwordUpdateBookmark.disabled = false;
        elements.bookmarkWarning.classList.add('hidden');
    }
    
    elements.passwordModal.classList.remove('hidden');
}

function hidePasswordModal() {
    elements.passwordModal.classList.add('hidden');
}

function showLoadingModal(message) {
    elements.loadingMessage.textContent = message;
    elements.loadingModal.classList.remove('hidden');
}

function hideLoadingModal() {
    elements.loadingModal.classList.add('hidden');
}

function showPasswordResultModal(result) {
    generatedPassword = result.password;
    
    elements.resultUsername.textContent = result.username;
    elements.resultPassword.textContent = '••••••••••••';
    elements.resultPassword.dataset.password = result.password;
    
    // Show/hide status items
    if (result.keychainSaved) {
        elements.resultKeychain.classList.remove('hidden');
    } else {
        elements.resultKeychain.classList.add('hidden');
    }
    
    if (result.bookmarkUpdated) {
        elements.resultBookmark.classList.remove('hidden');
    } else {
        elements.resultBookmark.classList.add('hidden');
    }
    
    elements.passwordResultModal.classList.remove('hidden');
}

function hidePasswordResultModal() {
    elements.passwordResultModal.classList.add('hidden');
    // Clear password from memory
    generatedPassword = '';
    elements.resultPassword.textContent = '••••••••••••';
    elements.resultPassword.dataset.password = '';
    
    // Show restart notification if bookmark was created
    if (state.pendingRestartNotification) {
        state.pendingRestartNotification = false;
        showInfoModal(
            'Bookmark Created',
            'Windows App bookmark has been created. Please restart Windows App for the new bookmark to appear in the list. This is a known limitation when creating bookmarks from the command line.'
        );
    }
}

function togglePasswordVisibility() {
    const passwordEl = elements.resultPassword;
    if (passwordEl.textContent === '••••••••••••') {
        passwordEl.textContent = passwordEl.dataset.password;
    } else {
        passwordEl.textContent = '••••••••••••';
    }
}

async function generateWindowsPassword() {
    if (!state.selectedConnection || isLinuxConnection(state.selectedConnection)) {
        return;
    }
    showPasswordModal();
}

async function executePasswordGeneration() {
    if (!state.selectedConnection || isLinuxConnection(state.selectedConnection)) {
        return;
    }
    
    const username = elements.passwordUsername.value.trim() || 'Administrator';
    const saveToKeychain = elements.passwordSaveKeychain.checked;
    const updateBookmark = elements.passwordUpdateBookmark.checked && state.windowsAppInstalled;
    
    // No need to check for running tunnel - we use the connection's fixed port
    
    hidePasswordModal();
    showLoadingModal('Generating Windows password...\nThis may take up to 90 seconds.');
    
    try {
        const result = await window.go.main.App.GenerateWindowsPassword({
            connectionId: state.selectedConnection.id,
            username: username,
            saveToKeychain: saveToKeychain,
            updateBookmark: updateBookmark
        });
        
        hideLoadingModal();
        
        if (result.success) {
            // Update local connection state
            state.selectedConnection.username = result.username;
            if (result.bookmarkUpdated) {
                state.selectedConnection.hasBookmark = true;
                state.selectedConnection.bookmarkHasCreds = true;
            }
            
            // Update the connection in the list
            const connIndex = state.connections.findIndex(c => c.id === state.selectedConnection.id);
            if (connIndex >= 0) {
                state.connections[connIndex].username = result.username;
                if (result.bookmarkUpdated) {
                    state.connections[connIndex].hasBookmark = true;
                    state.connections[connIndex].bookmarkHasCreds = true;
                }
            }
            
            // Update UI
            const detailUsername = document.getElementById('detail-username');
            if (detailUsername) {
                detailUsername.textContent = result.username;
            }
            updateBookmarkStatusDisplay(state.selectedConnection);
            
            showPasswordResultModal(result);
        } else {
            showToast('Failed to generate password: ' + result.error, 'error');
        }
    } catch (error) {
        hideLoadingModal();
        showToast('Failed to generate password: ' + error.message, 'error');
    }
}

function copyCredential(elementId) {
    const element = document.getElementById(elementId);
    if (!element) return;
    
    let text = element.textContent;
    // For password, use the stored value if it's masked
    if (elementId === 'result-password' && text === '••••••••••••') {
        text = element.dataset.password;
    }
    
    navigator.clipboard.writeText(text).then(() => {
        showToast('Copied to clipboard', 'success');
    }).catch(() => {
        showToast('Failed to copy', 'error');
    });
}

// ==================== UI Helpers ====================

function showView(view) {
    state.currentView = view;
    
    elements.connectionDetailsView.classList.add('hidden');
    elements.newConnectionView.classList.add('hidden');
    elements.emptyStateView.classList.add('hidden');
    
    switch (view) {
        case 'details':
            elements.connectionDetailsView.classList.remove('hidden');
            break;
        case 'new':
            elements.newConnectionView.classList.remove('hidden');
            break;
        case 'empty':
            elements.emptyStateView.classList.remove('hidden');
            break;
    }
}

function updateButtons() {
    // Global tunnel buttons
    const hasActiveTunnels = state.tunnels.some(t => t.status === 'running' || t.status === 'starting');
    elements.stopAllBtn.disabled = !hasActiveTunnels;
    
    // Details view buttons (Windows vs Linux — only show relevant actions)
    if (state.selectedConnection) {
        const conn = state.selectedConnection;
        const linux = isLinuxConnection(conn);
        const activeTunnel = getActiveConnectionTunnel(conn);
        const hasActive = activeTunnel != null;
        const isRunning = activeTunnel && activeTunnel.status === 'running';

        elements.startTunnelBtn.disabled = state.isStartingTunnel || hasActive;

        const isWindowsConn = !linux;
        const hasWindowsRemoteUi = state.freeRDPInstalled || state.windowsAppInstalled;
        const showWindowsActions = isWindowsConn && hasWindowsRemoteUi;
        if (elements.detailActionsWindows) {
            elements.detailActionsWindows.classList.toggle('hidden', !showWindowsActions);
        }
        if (elements.connectFreeRDPBtn) {
            elements.connectFreeRDPBtn.classList.toggle('hidden', !state.freeRDPInstalled);
        }
        const showFreeRdp = isWindowsConn && state.freeRDPInstalled;
        elements.connectFreeRDPBtn.disabled =
            !showFreeRdp || state.isStartingTunnel || (hasActive && !isRunning);

        if (elements.openWindowsAppBtn) {
            elements.openWindowsAppBtn.classList.toggle('hidden', !state.windowsAppInstalled);
            elements.openWindowsAppBtn.disabled = !state.windowsAppInstalled;
            elements.openWindowsAppBtn.title = state.windowsAppInstalled
                ? 'Open Windows App'
                : 'Windows App not installed';
        }

        if (elements.detailActionsLinux) {
            elements.detailActionsLinux.classList.toggle('hidden', !linux);
        }
        if (elements.openSshBtn) {
            elements.openSshBtn.disabled =
                !linux || state.isStartingTunnel || (hasActive && !isRunning);
        }

        elements.stopTunnelBtn.disabled = !hasActive;
        elements.copyAddressBtn.disabled = false;

        if (elements.overflowMenuWindows) {
            elements.overflowMenuWindows.classList.toggle('hidden', linux);
        }
        if (elements.overflowMenuLinux) {
            elements.overflowMenuLinux.classList.toggle('hidden', !linux);
        }
        if (elements.menuCreateBookmark) {
            elements.menuCreateBookmark.disabled = !state.windowsAppInstalled;
            elements.menuCreateBookmark.classList.toggle('hidden', !state.windowsAppInstalled);
        }
        if (elements.menuGeneratePassword) {
            elements.menuGeneratePassword.classList.remove('hidden');
        }
        if (elements.menuSetSSHUser) {
            elements.menuSetSSHUser.classList.remove('hidden');
        }
    } else {
        if (elements.detailActionsWindows) {
            elements.detailActionsWindows.classList.add('hidden');
        }
        if (elements.detailActionsLinux) {
            elements.detailActionsLinux.classList.add('hidden');
        }
        if (elements.overflowMenuWindows) {
            elements.overflowMenuWindows.classList.remove('hidden');
        }
        if (elements.overflowMenuLinux) {
            elements.overflowMenuLinux.classList.add('hidden');
        }
    }

    // New connection form
    const vm = state.newConnection.vm;
    const canSave = !!(state.newConnection.project && vm);
    elements.saveConnectionBtn.disabled = !canSave;
    elements.saveConnectionBtn.title = '';
}

function updateLogsUI(tunnel) {
    if (!tunnel?.logs?.length) {
        elements.logsContainer.innerHTML = '<div class="log-placeholder">No logs yet...</div>';
        return;
    }
    
    elements.logsContainer.innerHTML = tunnel.logs.map(log => 
        `<div class="log-entry">${escapeHtml(log)}</div>`
    ).join('');
    elements.logsContainer.scrollTop = elements.logsContainer.scrollHeight;
}

function toggleOverflowMenu() {
    elements.overflowMenu.classList.toggle('hidden');
}

function hideOverflowMenu() {
    elements.overflowMenu.classList.add('hidden');
}

function startStatusPolling() {
    setInterval(async () => {
        if (state.tunnels.length === 0 && !state.selectedConnection) return;
        
        try {
            const tunnels = await window.go.main.App.GetTunnels();
            state.tunnels = tunnels || [];
            
            if (state.selectedConnection) {
                updateConnectionStatus();
            }
            renderConnectionsList();
            updateButtons();
        } catch (error) {
            console.error('Polling error:', error);
        }
    }, 1000);
}

// ==================== Event Listeners ====================

function setupEventListeners() {
    // Auth
    elements.authBtn.addEventListener('click', runAuthentication);
    elements.installGcloudBtn.addEventListener('click', openGcloudInstallPage);
    elements.checkGcloudBtn.addEventListener('click', recheckGcloud);
    if (elements.footerGoogleSignIn) {
        elements.footerGoogleSignIn.addEventListener('click', runADCLoginFromFooter);
    }
    if (elements.footerGoogleSignOut) {
        elements.footerGoogleSignOut.addEventListener('click', runADCRevokeFromFooter);
    }
    
    // Top bar
    elements.openWindowsAppBtn.addEventListener('click', openWindowsApp);
    
    // Connections panel
    let connectionsSearchDebounce;
    if (elements.connectionsSearch) {
        elements.connectionsSearch.addEventListener('input', () => {
            clearTimeout(connectionsSearchDebounce);
            connectionsSearchDebounce = setTimeout(() => renderConnectionsList(), 200);
        });
    }
    elements.newConnectionBtn.addEventListener('click', showNewConnectionForm);
    
    // Details view
    elements.menuBtn.addEventListener('click', toggleOverflowMenu);
    elements.menuCreateBookmark.addEventListener('click', createWindowsAppBookmark);
    elements.menuGeneratePassword.addEventListener('click', generateWindowsPassword);
    if (elements.menuSetSSHUser) {
        elements.menuSetSSHUser.addEventListener('click', showSSHUserModal);
    }
    if (elements.menuInstallSSHPubkey) {
        elements.menuInstallSSHPubkey.addEventListener('click', showInstallSSHPubkeyModal);
    }
    if (elements.menuGenerateSSHKey) {
        elements.menuGenerateSSHKey.addEventListener('click', showGenerateSSHKeyModal);
    }
    elements.menuDeleteConnection.addEventListener('click', deleteConnection);
    elements.startTunnelBtn.addEventListener('click', startTunnel);
    elements.connectFreeRDPBtn.addEventListener('click', connectWithFreeRDP);
    if (elements.openSshBtn) {
        elements.openSshBtn.addEventListener('click', launchSSHSession);
    }
    elements.stopTunnelBtn.addEventListener('click', stopTunnel);
    elements.copyAddressBtn.addEventListener('click', copyAddress);
    elements.copyLogsBtn.addEventListener('click', copyLogs);
    elements.clearLogsBtn.addEventListener('click', () => {
        elements.logsContainer.innerHTML = '<div class="log-placeholder">Logs cleared...</div>';
    });
    
    // New connection view
    elements.cancelConnectionBtn.addEventListener('click', cancelNewConnection);
    elements.saveConnectionBtn.addEventListener('click', saveConnection);
    
    // Panel footer buttons
    elements.stopAllBtn.addEventListener('click', stopAllTunnels);
    
    // Project search
    let projectSearchTimeout;
    elements.projectSearch.addEventListener('input', (e) => {
        clearTimeout(projectSearchTimeout);
        projectSearchTimeout = setTimeout(() => loadProjects(e.target.value), 300);
    });
    
    // VM search
    let vmSearchTimeout;
    elements.vmSearch.addEventListener('input', (e) => {
        if (!state.newConnection.project) return;
        clearTimeout(vmSearchTimeout);
        vmSearchTimeout = setTimeout(() => loadVMs(state.newConnection.project.id, e.target.value), 300);
    });
    
    // Close menu when clicking outside
    document.addEventListener('click', (e) => {
        if (!elements.menuBtn.contains(e.target) && !elements.overflowMenu.contains(e.target)) {
            hideOverflowMenu();
        }
    });
    
    // Password modal events
    if (elements.sshUserModalClose) {
        elements.sshUserModalClose.addEventListener('click', hideSSHUserModal);
    }
    if (elements.sshUserCancelBtn) {
        elements.sshUserCancelBtn.addEventListener('click', hideSSHUserModal);
    }
    if (elements.sshUserSaveBtn) {
        elements.sshUserSaveBtn.addEventListener('click', saveSSHUsernameFromModal);
    }
    if (elements.sshUserModal) {
        const sshBackdrop = elements.sshUserModal.querySelector('.modal-backdrop');
        if (sshBackdrop) {
            sshBackdrop.addEventListener('click', hideSSHUserModal);
        }
    }

    if (elements.sshPubkeyModalClose) {
        elements.sshPubkeyModalClose.addEventListener('click', hideInstallSSHPubkeyModal);
    }
    if (elements.sshPubkeyCancelBtn) {
        elements.sshPubkeyCancelBtn.addEventListener('click', hideInstallSSHPubkeyModal);
    }
    if (elements.sshPubkeyInstallBtn) {
        elements.sshPubkeyInstallBtn.addEventListener('click', executeInstallSSHPubkey);
    }
    if (elements.sshPubkeyModal) {
        const b = elements.sshPubkeyModal.querySelector('.modal-backdrop');
        if (b) {
            b.addEventListener('click', hideInstallSSHPubkeyModal);
        }
    }

    if (elements.sshGenerateKeyModalClose) {
        elements.sshGenerateKeyModalClose.addEventListener('click', hideGenerateSSHKeyModal);
    }
    if (elements.sshGenerateKeyCancelBtn) {
        elements.sshGenerateKeyCancelBtn.addEventListener('click', hideGenerateSSHKeyModal);
    }
    if (elements.sshGenerateKeyRunBtn) {
        elements.sshGenerateKeyRunBtn.addEventListener('click', executeGenerateSSHKeyPair);
    }
    if (elements.sshGenerateKeyModal) {
        const b = elements.sshGenerateKeyModal.querySelector('.modal-backdrop');
        if (b) {
            b.addEventListener('click', hideGenerateSSHKeyModal);
        }
    }

    if (elements.sshKeyResultModalClose) {
        elements.sshKeyResultModalClose.addEventListener('click', hideSSHKeyResultModal);
    }
    if (elements.sshKeyResultDoneBtn) {
        elements.sshKeyResultDoneBtn.addEventListener('click', hideSSHKeyResultModal);
    }
    if (elements.sshKeyResultModal) {
        const b = elements.sshKeyResultModal.querySelector('.modal-backdrop');
        if (b) {
            b.addEventListener('click', hideSSHKeyResultModal);
        }
    }

    elements.passwordModalClose.addEventListener('click', hidePasswordModal);
    elements.passwordCancelBtn.addEventListener('click', hidePasswordModal);
    elements.passwordGenerateBtn.addEventListener('click', executePasswordGeneration);
    elements.passwordModal.querySelector('.modal-backdrop').addEventListener('click', hidePasswordModal);
    
    // Password result modal events
    elements.passwordDoneBtn.addEventListener('click', hidePasswordResultModal);
    elements.togglePasswordBtn.addEventListener('click', togglePasswordVisibility);
    elements.passwordResultModal.querySelector('.modal-backdrop').addEventListener('click', hidePasswordResultModal);
    
    // Copy buttons
    document.querySelectorAll('.btn-copy').forEach(btn => {
        btn.addEventListener('click', () => {
            const targetId = btn.dataset.copy;
            if (targetId) {
                copyCredential(targetId);
            }
        });
    });
    
    // Confirm modal events
    elements.confirmCancelBtn.addEventListener('click', () => hideConfirm(false));
    elements.confirmOkBtn.addEventListener('click', () => hideConfirm(true));
    elements.confirmModal.querySelector('.modal-backdrop').addEventListener('click', () => hideConfirm(false));
    
    // Info modal events
    elements.infoOkBtn.addEventListener('click', hideInfoModal);
    elements.infoModal.querySelector('.modal-backdrop').addEventListener('click', hideInfoModal);
    
    // Bookmark modal events
    elements.bookmarkModalClose.addEventListener('click', hideBookmarkModal);
    elements.bookmarkCancelBtn.addEventListener('click', hideBookmarkModal);
    elements.bookmarkCreateBtn.addEventListener('click', executeBookmarkCreation);
    elements.bookmarkModal.querySelector('.modal-backdrop').addEventListener('click', hideBookmarkModal);
    elements.bookmarkWithPassword.addEventListener('change', (e) => {
        if (e.target.checked) {
            elements.bookmarkPasswordOptions.classList.remove('hidden');
        } else {
            elements.bookmarkPasswordOptions.classList.add('hidden');
        }
    });

    // Inline copy buttons (for FreeRDP banner)
    document.querySelectorAll('.btn-copy-inline').forEach(btn => {
        btn.addEventListener('click', (e) => {
            e.stopPropagation();
            const text = btn.dataset.copyText;
            if (text) {
                navigator.clipboard.writeText(text).then(() => {
                    showToast('Command copied!', 'success');
                });
            }
        });
    });
}

// ==================== Utilities ====================

function showToast(message, type = 'info') {
    const container = document.getElementById('toast-container');
    if (!container) return;

    const toast = document.createElement('div');
    toast.className = `toast ${type}`;
    toast.textContent = message;
    container.appendChild(toast);
    
    setTimeout(() => {
        toast.style.opacity = '0';
        toast.style.transform = 'translateX(20px)';
        toast.style.transition = 'all 0.3s ease';
        setTimeout(() => toast.remove(), 300);
    }, 3000);
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Initialize
document.addEventListener('DOMContentLoaded', init);
