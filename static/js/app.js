// 全局变量
let metrics = [];
let logs = [];

// DOM元素
const totalMetricsEl = document.getElementById('totalMetrics');
const activeMetricsEl = document.getElementById('activeMetrics');
const serviceStatusEl = document.getElementById('serviceStatus');
const lastUpdateEl = document.getElementById('lastUpdate');
const metricsContainerEl = document.getElementById('metricsContainer');
const logsContainerEl = document.getElementById('logsContainer');
const addMetricModalEl = document.getElementById('addMetricModal');
const addMetricFormEl = document.getElementById('addMetricForm');

// 初始化
document.addEventListener('DOMContentLoaded', function() {
    initializeEventListeners();
    loadMetrics();
    startAutoRefresh();
    addLog('HTTP拉取指标数据提供器已启动');
});

// 初始化事件监听器
function initializeEventListeners() {
    // 刷新按钮
    document.getElementById('refreshBtn').addEventListener('click', loadMetrics);
    
    // 添加指标按钮
    document.getElementById('addMetricBtn').addEventListener('click', openAddMetricModal);
    
    // 清空日志按钮
    document.getElementById('clearLogsBtn').addEventListener('click', clearLogs);
    
    // 模态框关闭
    document.querySelector('.close').addEventListener('click', closeModal);
    
    // 点击模态框外部关闭
    window.addEventListener('click', function(event) {
        if (event.target === addMetricModalEl) {
            closeModal();
        }
    });
    
    // 表单提交
    addMetricFormEl.addEventListener('submit', handleAddMetric);
}

// 加载指标数据
async function loadMetrics() {
    try {
        const response = await fetch('/web/metrics');
        const data = await response.json();
        
        metrics = data.metrics || [];
        updateStatusDisplay();
        renderMetrics();
        updateLastUpdateTime();
        addLog(`已加载 ${metrics.length} 个指标`);
    } catch (error) {
        console.error('加载指标失败:', error);
        addLog('加载指标失败: ' + error.message);
        showError('加载指标数据失败');
    }
}

// 更新状态显示
function updateStatusDisplay() {
    const activeCount = metrics.filter(m => m.active).length;
    
    totalMetricsEl.textContent = metrics.length;
    activeMetricsEl.textContent = activeCount;
    serviceStatusEl.textContent = '运行中';
}

// 渲染指标列表
function renderMetrics() {
    if (metrics.length === 0) {
        metricsContainerEl.innerHTML = `
            <div class="loading">
                <span class="icon">📊</span>
                <p>暂无指标数据</p>
                <p>点击"添加指标"开始配置</p>
            </div>
        `;
        return;
    }
    
    const metricsHtml = metrics.map(metric => `
        <div class="metric-card">
            <div class="metric-header">
                <div class="metric-name">${metric.name}</div>
                <div class="metric-actions">
                    <button class="btn btn-secondary" onclick="testMetric(${metric.id})">
                        <span class="icon">🧪</span> 测试
                    </button>
                    <button class="btn btn-danger" onclick="deleteMetric(${metric.id})">
                        <span class="icon">🗑️</span> 删除
                    </button>
                </div>
            </div>
            <div class="metric-details">
                <div class="metric-detail">
                    <div class="metric-detail-label">当前值</div>
                    <div class="metric-detail-value">${metric.value.toFixed(3)} ${metric.unit}</div>
                </div>
                <div class="metric-detail">
                    <div class="metric-detail-label">数据类型</div>
                    <div class="metric-detail-value">${getDataTypeLabel(metric.data_type)}</div>
                </div>
                <div class="metric-detail">
                    <div class="metric-detail-label">取值范围</div>
                    <div class="metric-detail-value">${metric.min_value} - ${metric.max_value}</div>
                </div>
                <div class="metric-detail">
                    <div class="metric-detail-label">变化率</div>
                    <div class="metric-detail-value">${metric.change_rate}/秒</div>
                </div>
                <div class="metric-detail">
                    <div class="metric-detail-label">API端点</div>
                    <div class="metric-detail-value">
                        <code>/api/metrics/${metric.id}</code>
                    </div>
                </div>
                <div class="metric-detail">
                    <div class="metric-detail-label">认证</div>
                    <div class="metric-detail-value">${metric.auth_token ? '需要Token' : '无需认证'}</div>
                </div>
            </div>
            <div class="metric-status">
                <div class="metric-info">
                    <small>创建时间: ${metric.created_at}</small>
                </div>
                <div class="status-badge ${metric.active ? 'status-active' : 'status-inactive'}">
                    ${metric.active ? '激活' : '停用'}
                </div>
            </div>
        </div>
    `).join('');
    
    metricsContainerEl.innerHTML = metricsHtml;
}

// 获取数据类型标签
function getDataTypeLabel(dataType) {
    const labels = {
        'number': '数值',
        'percentage': '百分比',
        'count': '计数'
    };
    return labels[dataType] || dataType;
}

// 测试指标
async function testMetric(id) {
    try {
        const metric = metrics.find(m => m.id === id);
        if (!metric) return;
        
        const headers = {};
        if (metric.auth_token) {
            headers['X-API-Token'] = metric.auth_token;
        }
        
        const response = await fetch(`/api/metrics/${id}`, { headers });
        const data = await response.json();
        
        if (response.ok) {
            addLog(`测试指标 "${metric.name}" 成功: ${data.value} ${metric.unit}`);
            alert(`测试成功！\n指标: ${metric.name}\n当前值: ${data.value} ${metric.unit}\n时间: ${data.timestamp}`);
        } else {
            addLog(`测试指标 "${metric.name}" 失败: ${data.error}`);
            alert(`测试失败: ${data.error}`);
        }
    } catch (error) {
        console.error('测试指标失败:', error);
        addLog(`测试指标失败: ${error.message}`);
        alert('测试失败: ' + error.message);
    }
}

// 删除指标
async function deleteMetric(id) {
    const metric = metrics.find(m => m.id === id);
    if (!metric) return;
    
    if (!confirm(`确定要删除指标 "${metric.name}" 吗？`)) {
        return;
    }
    
    try {
        const response = await fetch(`/api/metrics/${id}`, {
            method: 'DELETE'
        });
        
        if (response.ok) {
            addLog(`指标 "${metric.name}" 删除成功`);
            loadMetrics(); // 重新加载指标列表
        } else {
            const data = await response.json();
            addLog(`删除指标失败: ${data.error}`);
            alert('删除失败: ' + data.error);
        }
    } catch (error) {
        console.error('删除指标失败:', error);
        addLog(`删除指标失败: ${error.message}`);
        alert('删除失败: ' + error.message);
    }
}

// 打开添加指标模态框
function openAddMetricModal() {
    addMetricModalEl.style.display = 'block';
    addMetricFormEl.reset();
}

// 关闭模态框
function closeModal() {
    addMetricModalEl.style.display = 'none';
}

// 处理添加指标
async function handleAddMetric(event) {
    event.preventDefault();
    
    const formData = new FormData(addMetricFormEl);
    const data = {
        name: formData.get('name'),
        description: formData.get('description'),
        unit: formData.get('unit'),
        data_type: formData.get('data_type'),
        min_value: parseFloat(formData.get('min_value')),
        max_value: parseFloat(formData.get('max_value')),
        change_rate: parseFloat(formData.get('change_rate')),
        auth_token: formData.get('auth_token'),
        format: 'json',
        active: formData.get('active') === 'on'
    };
    
    try {
        const response = await fetch('/api/metrics', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(data)
        });
        
        if (response.ok) {
            const newMetric = await response.json();
            addLog(`指标 "${newMetric.name}" 创建成功`);
            closeModal();
            loadMetrics(); // 重新加载指标列表
        } else {
            const errorData = await response.json();
            addLog(`创建指标失败: ${errorData.error}`);
            alert('创建失败: ' + errorData.error);
        }
    } catch (error) {
        console.error('创建指标失败:', error);
        addLog(`创建指标失败: ${error.message}`);
        alert('创建失败: ' + error.message);
    }
}

// 添加日志
function addLog(message) {
    const now = new Date();
    const timeStr = now.toTimeString().substring(0, 8);
    
    logs.unshift({
        time: `[${timeStr}]`,
        message: message
    });
    
    // 限制日志数量
    if (logs.length > 100) {
        logs = logs.slice(0, 100);
    }
    
    renderLogs();
}

// 渲染日志
function renderLogs() {
    const logsHtml = logs.map(log => `
        <div class="log-entry">
            <div class="log-time">${log.time}</div>
            <div class="log-message">${log.message}</div>
        </div>
    `).join('');
    
    logsContainerEl.innerHTML = logsHtml;
}

// 清空日志
function clearLogs() {
    logs = [];
    renderLogs();
    addLog('日志已清空');
}

// 更新最后更新时间
function updateLastUpdateTime() {
    const now = new Date();
    lastUpdateEl.textContent = now.toLocaleTimeString();
}

// 开始自动刷新
function startAutoRefresh() {
    setInterval(() => {
        loadMetrics();
    }, 5000); // 每5秒刷新一次
}

// 显示错误信息
function showError(message) {
    metricsContainerEl.innerHTML = `
        <div class="loading">
            <span class="icon">❌</span>
            <p>加载失败</p>
            <p>${message}</p>
        </div>
    `;
}
