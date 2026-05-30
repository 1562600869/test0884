const API_BASE = '/api';

let currentSprints = [];
let currentRequirements = [];

document.addEventListener('DOMContentLoaded', () => {
    initTabs();
    initFilters();
    initForms();
    loadSprints();
    loadRequirements();
    loadChanges();
    loadSprintSummaries();
    loadOnTimeRates();
    populateSprintSelects();
});

function initTabs() {
    document.querySelectorAll('.nav-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            document.querySelectorAll('.nav-btn').forEach(b => b.classList.remove('active'));
            document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
            btn.classList.add('active');
            document.getElementById(btn.dataset.tab).classList.add('active');
        });
    });
}

function initFilters() {
    document.getElementById('filter-sprint').addEventListener('change', loadRequirements);
    document.getElementById('filter-status').addEventListener('change', loadRequirements);
    document.getElementById('filter-priority').addEventListener('change', loadRequirements);
}

function initForms() {
    document.getElementById('sprint-form').addEventListener('submit', handleSprintSubmit);
    document.getElementById('requirement-form').addEventListener('submit', handleRequirementSubmit);
}

async function apiCall(url, method = 'GET', data = null) {
    const options = { method, headers: { 'Content-Type': 'application/json' } };
    if (data) options.body = JSON.stringify(data);
    const res = await fetch(API_BASE + url, options);
    const json = await res.json();
    if (!res.ok) throw new Error(json.error || 'Request failed');
    return json;
}

async function loadSprints() {
    try {
        currentSprints = await apiCall('/sprints');
        renderSprints();
        populateSprintSelects();
    } catch (e) {
        console.error('Failed to load sprints:', e);
    }
}

function renderSprints() {
    const tbody = document.getElementById('sprints-body');
    tbody.innerHTML = '';
    
    if (currentSprints.length === 0) {
        tbody.innerHTML = '<tr><td colspan="5" class="empty-state">暂无迭代数据</td></tr>';
        return;
    }

    currentSprints.forEach(sprint => {
        const tr = document.createElement('tr');
        tr.innerHTML = `
            <td><strong>${escapeHtml(sprint.name)}</strong></td>
            <td>${sprint.startDate || '-'}</td>
            <td>${sprint.endDate || '-'}</td>
            <td>${escapeHtml(sprint.description || '-')}</td>
            <td>
                <button class="btn-secondary" onclick='editSprint(${JSON.stringify(sprint).replace(/'/g, "&apos;")})">编辑</button>
                <button class="btn-danger" onclick="deleteSprint(${sprint.id})">删除</button>
            </td>
        `;
        tbody.appendChild(tr);
    });
}

function openSprintModal(sprint = null) {
    document.getElementById('sprint-modal').classList.add('active');
    document.getElementById('sprint-modal-title').textContent = sprint ? '编辑迭代' : '新建迭代';
    document.getElementById('sprint-id').value = sprint ? sprint.id : '';
    document.getElementById('sprint-name').value = sprint ? sprint.name : '';
    document.getElementById('sprint-start').value = sprint ? sprint.startDate : '';
    document.getElementById('sprint-end').value = sprint ? sprint.endDate : '';
    document.getElementById('sprint-desc').value = sprint ? (sprint.description || '') : '';
}

function editSprint(sprint) {
    openSprintModal(sprint);
}

function closeModal(modalId) {
    document.getElementById(modalId).classList.remove('active');
}

async function handleSprintSubmit(e) {
    e.preventDefault();
    const id = document.getElementById('sprint-id').value;
    const data = {
        name: document.getElementById('sprint-name').value,
        startDate: document.getElementById('sprint-start').value,
        endDate: document.getElementById('sprint-end').value,
        description: document.getElementById('sprint-desc').value
    };

    try {
        if (id) {
            await apiCall(`/sprints/${id}`, 'PUT', data);
        } else {
            await apiCall('/sprints', 'POST', data);
        }
        closeModal('sprint-modal');
        loadSprints();
        loadSprintSummaries();
        loadOnTimeRates();
    } catch (e) {
        alert('操作失败: ' + e.message);
    }
}

async function deleteSprint(id) {
    if (!confirm('确定要删除这个迭代吗？')) return;
    try {
        await apiCall(`/sprints/${id}`, 'DELETE');
        loadSprints();
        loadRequirements();
        loadSprintSummaries();
        loadOnTimeRates();
    } catch (e) {
        alert('删除失败: ' + e.message);
    }
}

function populateSprintSelects() {
    const filterSelect = document.getElementById('filter-sprint');
    const formSelect = document.getElementById('req-sprint');
    
    filterSelect.innerHTML = '<option value="">全部迭代</option>';
    formSelect.innerHTML = '';

    currentSprints.forEach(sprint => {
        filterSelect.innerHTML += `<option value="${sprint.id}">${escapeHtml(sprint.name)}</option>`;
        formSelect.innerHTML += `<option value="${sprint.id}">${escapeHtml(sprint.name)}</option>`;
    });
}

async function loadRequirements() {
    try {
        const sprintId = document.getElementById('filter-sprint').value;
        const status = document.getElementById('filter-status').value;
        const priority = document.getElementById('filter-priority').value;
        
        let url = '/requirements';
        const params = [];
        if (sprintId) params.push(`sprintId=${sprintId}`);
        if (status) params.push(`status=${status}`);
        if (priority) params.push(`priority=${priority}`);
        if (params.length) url += '?' + params.join('&');

        currentRequirements = await apiCall(url);
        renderRequirements();
    } catch (e) {
        console.error('Failed to load requirements:', e);
    }
}

function renderRequirements() {
    const tbody = document.getElementById('requirements-body');
    tbody.innerHTML = '';
    
    if (currentRequirements.length === 0) {
        tbody.innerHTML = '<tr><td colspan="9" class="empty-state">暂无需求数据</td></tr>';
        return;
    }

    currentRequirements.forEach(req => {
        const tr = document.createElement('tr');
        tr.innerHTML = `
            <td><strong>${escapeHtml(req.title)}</strong></td>
            <td>${escapeHtml(req.sprintName || '-')}</td>
            <td class="priority-${req.priority}">${req.priority}</td>
            <td>${req.estimatedHours || 0}</td>
            <td>${req.actualHours || 0}</td>
            <td><span class="status-badge status-${req.status}">${req.status}</span></td>
            <td>${req.plannedEndDate || '-'}</td>
            <td>${req.actualEndDate || '-'}</td>
            <td>
                <button class="btn-secondary" onclick='editRequirement(${JSON.stringify(req).replace(/'/g, "&apos;")})'>编辑</button>
                <button class="btn-danger" onclick="deleteRequirement(${req.id})">删除</button>
                <button class="btn-secondary" onclick="viewChanges(${req.id})">变更</button>
            </td>
        `;
        tbody.appendChild(tr);
    });
}

function openRequirementModal(req = null) {
    document.getElementById('requirement-modal').classList.add('active');
    document.getElementById('requirement-modal-title').textContent = req ? '编辑需求' : '新建需求';
    document.getElementById('req-id').value = req ? req.id : '';
    document.getElementById('req-title').value = req ? req.title : '';
    document.getElementById('req-sprint').value = req ? req.sprintId : (currentSprints[0]?.id || '');
    document.getElementById('req-priority').value = req ? req.priority : 'P2';
    document.getElementById('req-estimated').value = req ? req.estimatedHours : '';
    document.getElementById('req-actual').value = req ? req.actualHours : '';
    document.getElementById('req-status').value = req ? req.status : '待开发';
    document.getElementById('req-planned-end').value = req ? req.plannedEndDate : '';
    document.getElementById('req-actual-end').value = req ? req.actualEndDate : '';
}

function editRequirement(req) {
    openRequirementModal(req);
}

async function handleRequirementSubmit(e) {
    e.preventDefault();
    const id = document.getElementById('req-id').value;
    const data = {
        title: document.getElementById('req-title').value,
        sprintId: parseInt(document.getElementById('req-sprint').value, 10),
        priority: document.getElementById('req-priority').value,
        estimatedHours: parseFloat(document.getElementById('req-estimated').value) || 0,
        actualHours: parseFloat(document.getElementById('req-actual').value) || 0,
        status: document.getElementById('req-status').value,
        plannedEndDate: document.getElementById('req-planned-end').value,
        actualEndDate: document.getElementById('req-actual-end').value
    };

    try {
        if (id) {
            await apiCall(`/requirements/${id}`, 'PUT', data);
        } else {
            await apiCall('/requirements', 'POST', data);
        }
        closeModal('requirement-modal');
        loadRequirements();
        loadChanges();
        loadSprintSummaries();
        loadOnTimeRates();
    } catch (e) {
        alert('操作失败: ' + e.message);
    }
}

async function deleteRequirement(id) {
    if (!confirm('确定要删除这个需求吗？')) return;
    try {
        await apiCall(`/requirements/${id}`, 'DELETE');
        loadRequirements();
        loadChanges();
        loadSprintSummaries();
        loadOnTimeRates();
    } catch (e) {
        alert('删除失败: ' + e.message);
    }
}

function viewChanges(reqId) {
    document.querySelector(`[data-tab="changes"]`).click();
    const filter = document.createElement('input');
    filter.type = 'hidden';
    filter.id = 'temp-filter';
    filter.value = reqId;
    loadChanges(reqId);
}

async function loadChanges(requirementId = null) {
    try {
        let url = '/changes';
        if (requirementId) {
            url += `?requirementId=${requirementId}`;
        }
        const changes = await apiCall(url);
        renderChanges(changes);
    } catch (e) {
        console.error('Failed to load changes:', e);
    }
}

function renderChanges(changes) {
    const tbody = document.getElementById('changes-body');
    tbody.innerHTML = '';
    
    if (changes.length === 0) {
        tbody.innerHTML = '<tr><td colspan="7" class="empty-state">暂无变更记录</td></tr>';
        return;
    }

    changes.forEach(change => {
        const tr = document.createElement('tr');
        const time = change.createdAt ? new Date(change.createdAt).toLocaleString('zh-CN') : '-';
        tr.innerHTML = `
            <td>${escapeHtml(change.requirementTitle || '-')}</td>
            <td class="change-type-${change.changeType}">${change.changeType}</td>
            <td>${escapeHtml(change.oldValue || '-')}</td>
            <td>${escapeHtml(change.newValue || '-')}</td>
            <td>${escapeHtml(change.remark || '-')}</td>
            <td>${time}</td>
            <td><button class="btn-danger" onclick="deleteChange(${change.id})">删除</button></td>
        `;
        tbody.appendChild(tr);
    });
}

async function deleteChange(id) {
    if (!confirm('确定要删除这条变更记录吗？')) return;
    try {
        await apiCall(`/changes/${id}`, 'DELETE');
        loadChanges();
    } catch (e) {
        alert('删除失败: ' + e.message);
    }
}

async function loadSprintSummaries() {
    try {
        const summaries = await apiCall('/summary/sprints');
        renderSprintSummaries(summaries);
    } catch (e) {
        console.error('Failed to load summaries:', e);
    }
}

function renderSprintSummaries(summaries) {
    const tbody = document.getElementById('summary-body');
    tbody.innerHTML = '';
    
    if (summaries.length === 0) {
        tbody.innerHTML = '<tr><td colspan="11" class="empty-state">暂无数据</td></tr>';
        return;
    }

    summaries.forEach(summary => {
        const tr = document.createElement('tr');
        tr.innerHTML = `
            <td><strong>${escapeHtml(summary.sprintName)}</strong></td>
            <td>${summary.totalCount}</td>
            <td>${summary.completedCount}</td>
            <td>${summary.onTimeCount}</td>
            <td>${summary.delayedCount}</td>
            <td>${summary.cancelledCount}</td>
            <td><strong>${summary.completionRate.toFixed(1)}%</strong></td>
            <td><strong>${summary.onTimeRate.toFixed(1)}%</strong></td>
            <td>${summary.avgDelayHours.toFixed(1)}</td>
            <td>${summary.totalEstimated.toFixed(1)}</td>
            <td>${summary.totalActual.toFixed(1)}</td>
        `;
        tbody.appendChild(tr);
    });
}

async function loadOnTimeRates() {
    try {
        const rates = await apiCall('/summary/on-time-rate');
        renderOnTimeRates(rates);
        drawOnTimeChart(rates);
    } catch (e) {
        console.error('Failed to load on-time rates:', e);
    }
}

function renderOnTimeRates(rates) {
    const tbody = document.getElementById('on-time-body');
    tbody.innerHTML = '';
    
    if (rates.length === 0) {
        tbody.innerHTML = '<tr><td colspan="4" class="empty-state">暂无数据</td></tr>';
        return;
    }

    rates.forEach(rate => {
        const tr = document.createElement('tr');
        tr.innerHTML = `
            <td><strong>${escapeHtml(rate.sprintName)}</strong></td>
            <td>${rate.totalCount}</td>
            <td>${rate.onTimeCount}</td>
            <td><strong>${rate.onTimeRate.toFixed(1)}%</strong></td>
        `;
        tbody.appendChild(tr);
    });
}

function drawOnTimeChart(rates) {
    const canvas = document.getElementById('on-time-chart');
    const ctx = canvas.getContext('2d');
    
    const dpr = window.devicePixelRatio || 1;
    const rect = canvas.getBoundingClientRect();
    canvas.width = rect.width * dpr;
    canvas.height = rect.height * dpr;
    ctx.scale(dpr, dpr);
    
    const width = rect.width;
    const height = rect.height;
    const padding = { top: 40, right: 30, bottom: 60, left: 60 };
    const chartWidth = width - padding.left - padding.right;
    const chartHeight = height - padding.top - padding.bottom;

    ctx.clearRect(0, 0, width, height);

    if (rates.length === 0) return;

    ctx.strokeStyle = '#e4e7ed';
    ctx.lineWidth = 1;
    for (let i = 0; i <= 5; i++) {
        const y = padding.top + (chartHeight / 5) * i;
        ctx.beginPath();
        ctx.moveTo(padding.left, y);
        ctx.lineTo(width - padding.right, y);
        ctx.stroke();

        ctx.fillStyle = '#909399';
        ctx.font = '12px sans-serif';
        ctx.textAlign = 'right';
        ctx.fillText(`${100 - i * 20}%`, padding.left - 10, y + 4);
    }

    if (rates.length === 0) return;

    const barWidth = Math.min(60, chartWidth / rates.length * 0.6);
    const gap = chartWidth / rates.length;

    rates.forEach((rate, i) => {
        const x = padding.left + gap * i + gap / 2;
        const barHeight = (rate.onTimeRate / 100) * chartHeight;
        const y = padding.top + chartHeight - barHeight;

        const gradient = ctx.createLinearGradient(0, y, 0, padding.top + chartHeight);
        gradient.addColorStop(0, '#667eea');
        gradient.addColorStop(1, '#764ba2');
        ctx.fillStyle = gradient;
        
        const rx = x - barWidth / 2;
        const ry = y;
        const rw = barWidth;
        const rh = barHeight;
        const radius = 4;
        
        ctx.beginPath();
        ctx.moveTo(rx + radius, ry);
        ctx.lineTo(rx + rw - radius, ry);
        ctx.quadraticCurveTo(rx + rw, ry, rx + rw, ry + radius);
        ctx.lineTo(rx + rw, ry + rh);
        ctx.lineTo(rx, ry + rh);
        ctx.lineTo(rx, ry + radius);
        ctx.quadraticCurveTo(rx, ry, rx + radius, ry);
        ctx.closePath();
        ctx.fill();

        ctx.fillStyle = '#303133';
        ctx.font = 'bold 13px sans-serif';
        ctx.textAlign = 'center';
        ctx.fillText(`${rate.onTimeRate.toFixed(1)}%`, x, y - 8);

        ctx.fillStyle = '#606266';
        ctx.font = '12px sans-serif';
        ctx.save();
        ctx.translate(x, padding.top + chartHeight + 20);
        ctx.rotate(-Math.PI / 6);
        ctx.fillText(rate.sprintName, 0, 0);
        ctx.restore();
    });

    ctx.strokeStyle = '#909399';
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.moveTo(padding.left, padding.top);
    ctx.lineTo(padding.left, padding.top + chartHeight);
    ctx.lineTo(width - padding.right, padding.top + chartHeight);
    ctx.stroke();

    ctx.fillStyle = '#303133';
    ctx.font = 'bold 14px sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText('各迭代准时交付率', width / 2, 25);
}

function escapeHtml(str) {
    if (!str) return '';
    const div = document.createElement('div');
    div.textContent = str;
    return div.innerHTML;
}

window.onclick = function(e) {
    if (e.target.classList.contains('modal')) {
        e.target.classList.remove('active');
    }
};
