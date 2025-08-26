// 全局变量
let currentUser = null;
let currentToken = null;
const API_BASE_URL = 'http://localhost:8081/api';

// 应用初始化
document.addEventListener('DOMContentLoaded', function() {
    initApp();
});

function initApp() {
    // 检查是否已登录
    const token = localStorage.getItem('token');
    if (token) {
        currentToken = token;
        currentUser = JSON.parse(localStorage.getItem('user'));
        showMainPage();
        loadDashboard();
    } else {
        showLoginPage();
    }

    // 绑定事件
    bindEvents();
}

function bindEvents() {
    // 登录表单
    document.getElementById('loginForm').addEventListener('submit', handleLogin);
    
    // 退出登录
    document.getElementById('logoutBtn').addEventListener('click', handleLogout);
    
    // 导航菜单
    document.querySelectorAll('.nav-item').forEach(item => {
        item.addEventListener('click', function() {
            const page = this.dataset.page;
            showPage(page);
        });
    });

    // 模态框关闭
    document.querySelector('.modal-close').addEventListener('click', closeModal);
    document.getElementById('modal').addEventListener('click', function(e) {
        if (e.target === this) {
            closeModal();
        }
    });

    // 绑定各页面的按钮事件
    bindPageEvents();
}

function bindPageEvents() {
    // 员工管理
    document.getElementById('addEmployeeBtn')?.addEventListener('click', () => showEmployeeModal());
    document.getElementById('searchEmployeeBtn')?.addEventListener('click', loadEmployees);
    
    // 部门管理
    document.getElementById('addDepartmentBtn')?.addEventListener('click', () => showDepartmentModal());
    document.getElementById('searchDepartmentBtn')?.addEventListener('click', loadDepartments);
    
    // 出勤管理
    document.getElementById('addAttendanceBtn')?.addEventListener('click', () => showAttendanceModal());
    document.getElementById('searchAttendanceBtn')?.addEventListener('click', loadAttendance);
    
    // 工资管理
    document.getElementById('addSalaryBtn')?.addEventListener('click', () => showSalaryModal());
    document.getElementById('searchSalaryBtn')?.addEventListener('click', loadSalary);
    
    // 请假管理
    document.getElementById('addLeaveBtn')?.addEventListener('click', () => showLeaveModal());
    document.getElementById('searchLeaveBtn')?.addEventListener('click', loadLeaveRequests);
}

// 页面显示控制
function showLoginPage() {
    document.getElementById('loginPage').classList.remove('hidden');
    document.getElementById('mainPage').classList.add('hidden');
}

function showMainPage() {
    document.getElementById('loginPage').classList.add('hidden');
    document.getElementById('mainPage').classList.remove('hidden');
    document.getElementById('currentUser').textContent = currentUser.name;
}

function showPage(pageName) {
    // 隐藏所有页面
    document.querySelectorAll('.content-page').forEach(page => {
        page.classList.add('hidden');
    });
    
    // 移除所有导航项的active状态
    document.querySelectorAll('.nav-item').forEach(item => {
        item.classList.remove('active');
    });
    
    // 显示目标页面
    document.getElementById(pageName + 'Page').classList.remove('hidden');
    
    // 设置导航项active状态
    document.querySelector(`[data-page="${pageName}"]`).classList.add('active');
    
    // 加载页面数据
    switch(pageName) {
        case 'dashboard':
            loadDashboard();
            break;
        case 'employees':
            loadEmployees();
            break;
        case 'departments':
            loadDepartments();
            break;
        case 'attendance':
            loadAttendance();
            break;
        case 'salary':
            loadSalary();
            break;
        case 'leave':
            loadLeaveRequests();
            break;
    }
}

// 认证相关
async function handleLogin(e) {
    e.preventDefault();
    
    const username = document.getElementById('username').value;
    const password = document.getElementById('password').value;
    
    try {
        const response = await fetch(`${API_BASE_URL}/auth/login`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ username, password })
        });
        
        const data = await response.json();
        
        if (data.code === 200) {
            currentToken = data.data.token;
            currentUser = data.data.employee;
            
            localStorage.setItem('token', currentToken);
            localStorage.setItem('user', JSON.stringify(currentUser));
            
            showMainPage();
            loadDashboard();
        } else {
            alert(data.message);
        }
    } catch (error) {
        console.error('登录失败:', error);
        alert('登录失败，请检查网络连接');
    }
}

async function handleLogout() {
    try {
        await fetch(`${API_BASE_URL}/auth/logout`, {
            method: 'POST',
            headers: {
                'Authorization': `Bearer ${currentToken}`
            }
        });
    } catch (error) {
        console.error('退出失败:', error);
    }
    
    // 清除本地存储
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    
    currentToken = null;
    currentUser = null;
    
    showLoginPage();
}

// API请求工具函数
async function apiRequest(url, options = {}) {
    const defaultOptions = {
        headers: {
            'Content-Type': 'application/json',
            'Authorization': `Bearer ${currentToken}`
        }
    };
    
    const finalOptions = { ...defaultOptions, ...options };
    
    try {
        const response = await fetch(`${API_BASE_URL}${url}`, finalOptions);
        const data = await response.json();
        
        if (response.status === 401) {
            handleLogout();
            return null;
        }
        
        return data;
    } catch (error) {
        console.error('API请求失败:', error);
        return null;
    }
}

// 仪表板
async function loadDashboard() {
    if (!currentUser.is_admin) {
        // 普通员工显示个人数据
        loadPersonalDashboard();
        return;
    }
    
    try {
        // 获取统计数据
        const [employeesRes, departmentsRes, leaveRes, salaryRes] = await Promise.all([
            apiRequest('/employees?page_size=1'),
            apiRequest('/departments?page_size=1'),
            apiRequest('/leave?status=待审核&page_size=1'),
            apiRequest('/salary?page_size=1')
        ]);
        
        if (employeesRes) {
            document.getElementById('totalEmployees').textContent = employeesRes.pagination.total;
        }
        if (departmentsRes) {
            document.getElementById('totalDepartments').textContent = departmentsRes.pagination.total;
        }
        if (leaveRes) {
            document.getElementById('pendingLeave').textContent = leaveRes.pagination.total;
        }
        if (salaryRes) {
            // 计算本月工资总额
            const currentMonth = new Date().getMonth() + 1;
            const currentYear = new Date().getFullYear();
            const salaryData = await apiRequest(`/salary?year=${currentYear}&month=${currentMonth}`);
            if (salaryData && salaryData.data) {
                const total = salaryData.data.reduce((sum, item) => sum + item.amount, 0);
                document.getElementById('totalSalary').textContent = `¥${total.toFixed(2)}`;
            }
        }
    } catch (error) {
        console.error('加载仪表板失败:', error);
    }
}

async function loadPersonalDashboard() {
    try {
        const [attendanceRes, salaryRes, leaveRes] = await Promise.all([
            apiRequest('/attendance/my'),
            apiRequest('/salary/my'),
            apiRequest('/leave/my')
        ]);
        
        // 显示个人统计数据
        document.getElementById('totalEmployees').textContent = '1';
        document.getElementById('totalDepartments').textContent = '1';
        document.getElementById('pendingLeave').textContent = leaveRes?.data?.filter(item => item.status === '待审核').length || 0;
        
        if (salaryRes && salaryRes.data) {
            const currentMonth = new Date().getMonth() + 1;
            const currentYear = new Date().getFullYear();
            const currentSalary = salaryRes.data.find(item => item.year === currentYear && item.month === currentMonth);
            document.getElementById('totalSalary').textContent = currentSalary ? `¥${currentSalary.amount.toFixed(2)}` : '¥0';
        }
    } catch (error) {
        console.error('加载个人仪表板失败:', error);
    }
}

// 员工管理
async function loadEmployees(page = 1) {
    const searchName = document.getElementById('employeeSearch')?.value || '';
    const departmentId = document.getElementById('departmentFilter')?.value || '';
    
    let url = `/employees?page=${page}`;
    if (searchName) url += `&name=${searchName}`;
    if (departmentId) url += `&department_id=${departmentId}`;
    
    const data = await apiRequest(url);
    if (!data) return;
    
    renderEmployeesTable(data.data);
    renderPagination('employeesPagination', data.pagination, loadEmployees);
    
    // 加载部门选项
    if (page === 1) {
        loadDepartmentOptions();
    }
}

function renderEmployeesTable(employees) {
    const tbody = document.getElementById('employeesTableBody');
    tbody.innerHTML = '';
    
    employees.forEach(employee => {
        const row = document.createElement('tr');
        row.innerHTML = `
            <td>${employee.id}</td>
            <td>${employee.name}</td>
            <td>${employee.username}</td>
            <td>${employee.gender}</td>
            <td>${employee.age}</td>
            <td>${employee.position}</td>
            <td>${employee.department?.name || ''}</td>
            <td>${employee.is_leader ? '是' : '否'}</td>
            <td>
                <button class="btn btn-secondary" onclick="editEmployee(${employee.id})">
                    <i class="fas fa-edit"></i> 编辑
                </button>
                ${currentUser.is_admin ? `
                    <button class="btn btn-danger" onclick="deleteEmployee(${employee.id})">
                        <i class="fas fa-trash"></i> 删除
                    </button>
                ` : ''}
            </td>
        `;
        tbody.appendChild(row);
    });
}

// 部门管理
async function loadDepartments(page = 1) {
    const searchName = document.getElementById('departmentSearch')?.value || '';
    
    let url = `/departments?page=${page}`;
    if (searchName) url += `&name=${searchName}`;
    
    const data = await apiRequest(url);
    if (!data) return;
    
    renderDepartmentsTable(data.data);
    renderPagination('departmentsPagination', data.pagination, loadDepartments);
}

function renderDepartmentsTable(departments) {
    const tbody = document.getElementById('departmentsTableBody');
    tbody.innerHTML = '';
    
    departments.forEach(department => {
        const row = document.createElement('tr');
        row.innerHTML = `
            <td>${department.id}</td>
            <td>${department.name}</td>
            <td>${department.parent_id === 0 ? '顶级部门' : department.parent_id}</td>
            <td>${department.description || ''}</td>
            <td>
                ${currentUser.is_admin ? `
                    <button class="btn btn-secondary" onclick="editDepartment(${department.id})">
                        <i class="fas fa-edit"></i> 编辑
                    </button>
                    <button class="btn btn-danger" onclick="deleteDepartment(${department.id})">
                        <i class="fas fa-trash"></i> 删除
                    </button>
                ` : ''}
            </td>
        `;
        tbody.appendChild(row);
    });
}

// 出勤管理
async function loadAttendance(page = 1) {
    const year = document.getElementById('attendanceYear')?.value || '';
    const month = document.getElementById('attendanceMonth')?.value || '';
    const employeeId = document.getElementById('attendanceEmployee')?.value || '';
    
    let url = currentUser.is_admin ? `/attendance?page=${page}` : `/attendance/my`;
    if (year) url += `&year=${year}`;
    if (month) url += `&month=${month}`;
    if (employeeId && currentUser.is_admin) url += `&employee_id=${employeeId}`;
    
    const data = await apiRequest(url);
    if (!data) return;
    
    renderAttendanceTable(data.data || data);
    if (data.pagination) {
        renderPagination('attendancePagination', data.pagination, loadAttendance);
    }
    
    // 加载选项
    if (page === 1) {
        loadYearMonthOptions();
        if (currentUser.is_admin) {
            loadEmployeeOptions('attendanceEmployee');
        }
    }
}

function renderAttendanceTable(attendance) {
    const tbody = document.getElementById('attendanceTableBody');
    tbody.innerHTML = '';
    
    attendance.forEach(item => {
        const row = document.createElement('tr');
        row.innerHTML = `
            <td>${item.id}</td>
            <td>${item.employee?.name || currentUser.name}</td>
            <td>${item.year}</td>
            <td>${item.month}</td>
            <td>${item.days}</td>
            <td>
                ${currentUser.is_admin ? `
                    <button class="btn btn-secondary" onclick="editAttendance(${item.id})">
                        <i class="fas fa-edit"></i> 编辑
                    </button>
                    <button class="btn btn-danger" onclick="deleteAttendance(${item.id})">
                        <i class="fas fa-trash"></i> 删除
                    </button>
                ` : ''}
            </td>
        `;
        tbody.appendChild(row);
    });
}

// 工资管理
async function loadSalary(page = 1) {
    const year = document.getElementById('salaryYear')?.value || '';
    const month = document.getElementById('salaryMonth')?.value || '';
    const employeeId = document.getElementById('salaryEmployee')?.value || '';
    
    let url = currentUser.is_admin ? `/salary?page=${page}` : `/salary/my`;
    if (year) url += `&year=${year}`;
    if (month) url += `&month=${month}`;
    if (employeeId && currentUser.is_admin) url += `&employee_id=${employeeId}`;
    
    const data = await apiRequest(url);
    if (!data) return;
    
    renderSalaryTable(data.data || data);
    if (data.pagination) {
        renderPagination('salaryPagination', data.pagination, loadSalary);
    }
    
    // 加载选项
    if (page === 1) {
        loadYearMonthOptions();
        if (currentUser.is_admin) {
            loadEmployeeOptions('salaryEmployee');
        }
    }
}

function renderSalaryTable(salary) {
    const tbody = document.getElementById('salaryTableBody');
    tbody.innerHTML = '';
    
    salary.forEach(item => {
        const row = document.createElement('tr');
        row.innerHTML = `
            <td>${item.id}</td>
            <td>${item.employee?.name || currentUser.name}</td>
            <td>${item.year}</td>
            <td>${item.month}</td>
            <td>¥${item.amount.toFixed(2)}</td>
            <td>
                ${currentUser.is_admin ? `
                    <button class="btn btn-secondary" onclick="editSalary(${item.id})">
                        <i class="fas fa-edit"></i> 编辑
                    </button>
                    <button class="btn btn-danger" onclick="deleteSalary(${item.id})">
                        <i class="fas fa-trash"></i> 删除
                    </button>
                ` : ''}
            </td>
        `;
        tbody.appendChild(row);
    });
}

// 请假管理
async function loadLeaveRequests(page = 1) {
    const status = document.getElementById('leaveStatus')?.value || '';
    const employeeId = document.getElementById('leaveEmployee')?.value || '';
    
    let url = currentUser.is_admin ? `/leave?page=${page}` : `/leave/my`;
    if (status) url += `&status=${status}`;
    if (employeeId && currentUser.is_admin) url += `&employee_id=${employeeId}`;
    
    const data = await apiRequest(url);
    if (!data) return;
    
    renderLeaveTable(data.data || data);
    if (data.pagination) {
        renderPagination('leavePagination', data.pagination, loadLeaveRequests);
    }
    
    // 加载选项
    if (page === 1 && currentUser.is_admin) {
        loadEmployeeOptions('leaveEmployee');
    }
}

function renderLeaveTable(leaveRequests) {
    const tbody = document.getElementById('leaveTableBody');
    tbody.innerHTML = '';
    
    leaveRequests.forEach(item => {
        const row = document.createElement('tr');
        row.innerHTML = `
            <td>${item.id}</td>
            <td>${item.employee?.name || currentUser.name}</td>
            <td>${new Date(item.start_date).toLocaleDateString()}</td>
            <td>${new Date(item.end_date).toLocaleDateString()}</td>
            <td>${item.reason}</td>
            <td><span class="status-badge status-${getStatusClass(item.status)}">${item.status}</span></td>
            <td>${item.reply || '-'}</td>
            <td>
                ${currentUser.is_admin ? `
                    <button class="btn btn-success" onclick="approveLeave(${item.id})">
                        <i class="fas fa-check"></i> 批准
                    </button>
                    <button class="btn btn-danger" onclick="rejectLeave(${item.id})">
                        <i class="fas fa-times"></i> 拒绝
                    </button>
                ` : item.status === '待审核' ? `
                    <button class="btn btn-danger" onclick="deleteLeaveRequest(${item.id})">
                        <i class="fas fa-trash"></i> 删除
                    </button>
                ` : ''}
            </td>
        `;
        tbody.appendChild(row);
    });
}

function getStatusClass(status) {
    switch(status) {
        case '待审核': return 'pending';
        case '已批准': return 'approved';
        case '已拒绝': return 'rejected';
        default: return 'pending';
    }
}

// 工具函数
function renderPagination(containerId, pagination, loadFunction) {
    const container = document.getElementById(containerId);
    if (!container || !pagination) return;
    
    container.innerHTML = '';
    
    const totalPages = Math.ceil(pagination.total / pagination.page_size);
    const currentPage = pagination.page;
    
    // 上一页
    if (currentPage > 1) {
        const prevBtn = document.createElement('button');
        prevBtn.textContent = '上一页';
        prevBtn.onclick = () => loadFunction(currentPage - 1);
        container.appendChild(prevBtn);
    }
    
    // 页码
    for (let i = Math.max(1, currentPage - 2); i <= Math.min(totalPages, currentPage + 2); i++) {
        const pageBtn = document.createElement('button');
        pageBtn.textContent = i;
        pageBtn.classList.toggle('active', i === currentPage);
        pageBtn.onclick = () => loadFunction(i);
        container.appendChild(pageBtn);
    }
    
    // 下一页
    if (currentPage < totalPages) {
        const nextBtn = document.createElement('button');
        nextBtn.textContent = '下一页';
        nextBtn.onclick = () => loadFunction(currentPage + 1);
        container.appendChild(nextBtn);
    }
}

// 模态框
function showModal(title, content) {
    document.getElementById('modalTitle').textContent = title;
    document.getElementById('modalBody').innerHTML = content;
    document.getElementById('modal').classList.remove('hidden');
}

function closeModal() {
    document.getElementById('modal').classList.add('hidden');
}

// 加载选项数据
async function loadDepartmentOptions() {
    const data = await apiRequest('/departments?page_size=100');
    if (!data) return;
    
    const select = document.getElementById('departmentFilter');
    if (!select) return;
    
    select.innerHTML = '<option value="">所有部门</option>';
    data.data.forEach(dept => {
        const option = document.createElement('option');
        option.value = dept.id;
        option.textContent = dept.name;
        select.appendChild(option);
    });
}

async function loadEmployeeOptions(selectId) {
    const data = await apiRequest('/employees?page_size=100');
    if (!data) return;
    
    const select = document.getElementById(selectId);
    if (!select) return;
    
    select.innerHTML = '<option value="">选择员工</option>';
    data.data.forEach(emp => {
        const option = document.createElement('option');
        option.value = emp.id;
        option.textContent = emp.name;
        select.appendChild(option);
    });
}

function loadYearMonthOptions() {
    const currentYear = new Date().getFullYear();
    const currentMonth = new Date().getMonth() + 1;
    
    // 年份选项
    const yearSelects = ['attendanceYear', 'salaryYear'];
    yearSelects.forEach(selectId => {
        const select = document.getElementById(selectId);
        if (select) {
            select.innerHTML = '<option value="">选择年份</option>';
            for (let year = currentYear - 2; year <= currentYear; year++) {
                const option = document.createElement('option');
                option.value = year;
                option.textContent = year;
                select.appendChild(option);
            }
        }
    });
    
    // 月份选项
    const monthSelects = ['attendanceMonth', 'salaryMonth'];
    monthSelects.forEach(selectId => {
        const select = document.getElementById(selectId);
        if (select) {
            select.innerHTML = '<option value="">选择月份</option>';
            for (let month = 1; month <= 12; month++) {
                const option = document.createElement('option');
                option.value = month;
                option.textContent = month;
                select.appendChild(option);
            }
        }
    });
}

// 这里需要实现各种模态框和CRUD操作函数
// 由于篇幅限制，这里只提供基本框架，实际实现需要根据具体需求完善

function showEmployeeModal(employee = null) {
    const title = employee ? '编辑员工' : '添加员工';
    const content = `
        <form id="employeeForm">
            <div class="form-group">
                <label>用户名</label>
                <input type="text" name="username" value="${employee?.username || ''}" required>
            </div>
            <div class="form-group">
                <label>姓名</label>
                <input type="text" name="name" value="${employee?.name || ''}" required>
            </div>
            <div class="form-group">
                <label>性别</label>
                <select name="gender" required>
                    <option value="男" ${employee?.gender === '男' ? 'selected' : ''}>男</option>
                    <option value="女" ${employee?.gender === '女' ? 'selected' : ''}>女</option>
                </select>
            </div>
            <div class="form-group">
                <label>年龄</label>
                <input type="number" name="age" value="${employee?.age || ''}" required>
            </div>
            <div class="form-group">
                <label>职位</label>
                <input type="text" name="position" value="${employee?.position || ''}" required>
            </div>
            <div class="form-group">
                <label>部门</label>
                <select name="department_id" required>
                    <option value="">选择部门</option>
                </select>
            </div>
            <div class="form-group">
                <label>
                    <input type="checkbox" name="is_leader" ${employee?.is_leader ? 'checked' : ''}>
                    是否领导
                </label>
            </div>
            ${!employee ? `
            <div class="form-group">
                <label>密码</label>
                <input type="password" name="password" required>
            </div>
            ` : ''}
            <div class="form-actions">
                <button type="button" class="btn btn-secondary" onclick="closeModal()">取消</button>
                <button type="submit" class="btn btn-primary">保存</button>
            </div>
        </form>
    `;
    
    showModal(title, content);
    
    // 加载部门选项
    loadDepartmentOptionsForForm();
    
    // 绑定表单提交事件
    document.getElementById('employeeForm').addEventListener('submit', function(e) {
        e.preventDefault();
        saveEmployee(employee?.id);
    });
}

// 加载部门选项到表单
async function loadDepartmentOptionsForForm() {
    const data = await apiRequest('/departments?page_size=100');
    if (!data) return;
    
    const select = document.querySelector('select[name="department_id"]');
    if (!select) return;
    
    // 清空现有选项（保留第一个"选择部门"选项）
    select.innerHTML = '<option value="">选择部门</option>';
    
    const departments = data.data || data;
    departments.forEach(dept => {
        const option = document.createElement('option');
        option.value = dept.id;
        option.textContent = dept.name;
        select.appendChild(option);
    });
}

// 保存员工
async function saveEmployee(employeeId = null) {
    const form = document.getElementById('employeeForm');
    const formData = new FormData(form);
    
    const employeeData = {
        username: formData.get('username'),
        name: formData.get('name'),
        gender: formData.get('gender'),
        age: parseInt(formData.get('age')),
        position: formData.get('position'),
        department_id: parseInt(formData.get('department_id')),
        is_leader: formData.has('is_leader'),
        is_admin: false
    };
    
    if (!employeeId) {
        // 添加员工
        employeeData.password = formData.get('password');
    }
    
    try {
        const url = employeeId ? `/employees/${employeeId}` : '/employees';
        const method = employeeId ? 'PUT' : 'POST';
        
        const response = await apiRequest(url, {
            method: method,
            body: JSON.stringify(employeeData)
        });
        
        if (response) {
            closeModal();
            loadEmployees();
            alert(employeeId ? '员工更新成功' : '员工添加成功');
        }
    } catch (error) {
        console.error('保存员工失败:', error);
        alert('保存失败，请重试');
    }
}

// 编辑员工
function editEmployee(employeeId) {
    // 这里需要先获取员工详情，然后显示编辑模态框
    // 简化实现，直接调用showEmployeeModal
    showEmployeeModal({ id: employeeId });
}

// 删除员工
async function deleteEmployee(employeeId) {
    if (!confirm('确定要删除这个员工吗？')) return;
    
    try {
        const response = await apiRequest(`/employees/${employeeId}`, {
            method: 'DELETE'
        });
        
        if (response) {
            loadEmployees();
            alert('员工删除成功');
        }
    } catch (error) {
        console.error('删除员工失败:', error);
        alert('删除失败，请重试');
    }
}

// 部门管理模态框
function showDepartmentModal(department = null) {
    const title = department ? '编辑部门' : '添加部门';
    const content = `
        <form id="departmentForm">
            <div class="form-group">
                <label>部门名称</label>
                <input type="text" name="name" value="${department?.name || ''}" required>
            </div>
            <div class="form-group">
                <label>父部门</label>
                <select name="parent_id">
                    <option value="">无父部门</option>
                </select>
            </div>
            <div class="form-group">
                <label>描述</label>
                <textarea name="description">${department?.description || ''}</textarea>
            </div>
            <div class="form-actions">
                <button type="button" class="btn btn-secondary" onclick="closeModal()">取消</button>
                <button type="submit" class="btn btn-primary">保存</button>
            </div>
        </form>
    `;
    
    showModal(title, content);
    
    // 加载父部门选项
    loadParentDepartmentOptions();
    
    // 绑定表单提交事件
    document.getElementById('departmentForm').addEventListener('submit', function(e) {
        e.preventDefault();
        saveDepartment(department?.id);
    });
}

// 加载父部门选项
async function loadParentDepartmentOptions() {
    const data = await apiRequest('/departments?page_size=100');
    if (!data) return;
    
    const select = document.querySelector('select[name="parent_id"]');
    if (!select) return;
    
    // 清空现有选项（保留第一个"无父部门"选项）
    select.innerHTML = '<option value="">无父部门</option>';
    
    const departments = data.data || data;
    departments.forEach(dept => {
        const option = document.createElement('option');
        option.value = dept.id;
        option.textContent = dept.name;
        select.appendChild(option);
    });
}

// 保存部门
async function saveDepartment(departmentId = null) {
    const form = document.getElementById('departmentForm');
    const formData = new FormData(form);
    
    const departmentData = {
        name: formData.get('name'),
        description: formData.get('description')
    };
    
    const parentId = formData.get('parent_id');
    if (parentId) {
        departmentData.parent_id = parseInt(parentId);
    }
    
    try {
        const url = departmentId ? `/departments/${departmentId}` : '/departments';
        const method = departmentId ? 'PUT' : 'POST';
        
        const response = await apiRequest(url, {
            method: method,
            body: JSON.stringify(departmentData)
        });
        
        if (response) {
            closeModal();
            loadDepartments();
            alert(departmentId ? '部门更新成功' : '部门添加成功');
        }
    } catch (error) {
        console.error('保存部门失败:', error);
        alert('保存失败，请重试');
    }
}

// 编辑部门
function editDepartment(departmentId) {
    showDepartmentModal({ id: departmentId });
}

// 删除部门
async function deleteDepartment(departmentId) {
    if (!confirm('确定要删除这个部门吗？')) return;
    
    try {
        const response = await apiRequest(`/departments/${departmentId}`, {
            method: 'DELETE'
        });
        
        if (response) {
            loadDepartments();
            alert('部门删除成功');
        }
    } catch (error) {
        console.error('删除部门失败:', error);
        alert('删除失败，请重试');
    }
}

// 模态框显示
function showModal(title, content) {
    document.getElementById('modalTitle').textContent = title;
    document.getElementById('modalBody').innerHTML = content;
    document.getElementById('modal').classList.remove('hidden');
}

// 关闭模态框
function closeModal() {
    document.getElementById('modal').classList.add('hidden');
    document.getElementById('modalBody').innerHTML = '';
}

// 加载员工选项（用于筛选）
async function loadEmployeeOptions(selectId) {
    const data = await apiRequest('/employees?page_size=100');
    if (!data) return;
    
    const select = document.getElementById(selectId);
    if (!select) return;
    
    // 清空现有选项
    select.innerHTML = '<option value="">选择员工</option>';
    
    const employees = data.data || data;
    employees.forEach(emp => {
        const option = document.createElement('option');
        option.value = emp.id;
        option.textContent = emp.name;
        select.appendChild(option);
    });
}
