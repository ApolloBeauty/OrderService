document.addEventListener('DOMContentLoaded', function() {
    console.log('Order Service UI loaded');
    
    const orderInput = document.getElementById('orderId');
    if (orderInput) {
        orderInput.focus();
    }
});

function searchOrder() {
    const orderId = document.getElementById('orderId').value.trim();
    if (!orderId) {
        showNotification('Введите ID заказа', 'error');
        return;
    }
    
    showLoading();
    
    fetch('/api/orders/' + encodeURIComponent(orderId))
        .then(response => {
            if (!response.ok) {
                return response.text().then(text => {
                    throw new Error(`HTTP ${response.status}: ${text}`);
                });
            }
            return response.json();
        })
        .then(data => {
            hideLoading();
            displayOrder(data);
        })
        .catch(error => {
            hideLoading();
            console.error('Search error:', error);
            displayError('Ошибка поиска заказа: ' + error.message);
        });
}

function loadAllOrders() {
    showLoading();
    
    fetch('/api/orders')
        .then(response => response.json())
        .then(data => {
            hideLoading();
            displayOrdersList(data);
        })
        .catch(error => {
            hideLoading();
            console.error('Load orders error:', error);
            displayError('Ошибка загрузки списка заказов: ' + error.message);
        });
}

function displayOrdersList(data) {
    const resultDiv = document.getElementById('result');
    const count = data.count || 0;
    
    let html = '<div class="success">✓ Найдено заказов: <strong>' + count + '</strong></div>';
    
    if (count === 0) {
        html += '<div class="order-section"><p class="no-data">Нет заказов для отображения</p></div>';
    } else if (data.ids && Array.isArray(data.ids) && data.ids.length > 0) {
        html += '<div class="order-section"><h3>Список ID заказов</h3><div class="orders-grid">';
        
        data.ids.forEach((id, index) => {
            const truncatedId = id.length > 20 ? id.substring(0, 20) + '...' : id;
            html += `
                <div class="info-item order-id-item" onclick="selectOrder('${id}')">
                    <div class="info-label">Заказ #${index + 1}</div>
                    <div class="info-value">${truncatedId}</div>
                    <div class="full-id">${id}</div>
                </div>
            `;
        });
        
        html += '</div></div>';
    } else {
        html += '<div class="order-section"><p class="no-data">Данные недоступны</p></div>';
    }
    
    resultDiv.innerHTML = html;
    resultDiv.classList.add('show');
    
    resultDiv.scrollIntoView({ behavior: 'smooth', block: 'start' });
}

function selectOrder(orderId) {
    document.getElementById('orderId').value = orderId;
    searchOrder();
}

function displayOrder(order) {
    const resultDiv = document.getElementById('result');
    
    if (!order || !order.order_uid) {
        displayError('Данные заказа не найдены');
        return;
    }
    
    let html = '<div class="success">✓ Заказ найден <span class="order-badge">' + order.order_uid.substring(0, 8) + '...</span></div>';
    
    html += '<div class="order-section">';
    html += '<h3>Основная информация</h3>';
    html += '<div class="info-grid">';
    html += infoItem('ID заказа', order.order_uid || 'N/A');
    html += infoItem('Трек-номер', order.track_number || 'N/A');
    html += infoItem('Entry', order.entry || 'N/A');
    html += infoItem('ID клиента', order.customer_id || 'N/A');
    html += infoItem('Служба доставки', order.delivery_service || 'N/A');
    html += safeDate(order.date_created, 'Дата создания');
    html += '</div></div>';
    
    if (order.delivery) {
        html += '<div class="order-section">';
        html += '<h3>Информация о доставке 📦</h3>';
        html += '<div class="info-grid">';
        html += infoItem('Получатель', order.delivery.name || 'N/A');
        html += infoItem('Телефон', order.delivery.phone || 'N/A');
        html += infoItem('Email', order.delivery.email || 'N/A');
        html += infoItem('Город', order.delivery.city || 'N/A');
        html += infoItem('Адрес', order.delivery.address || 'N/A');
        html += infoItem('Регион', order.delivery.region || 'N/A');
        html += infoItem('Индекс', order.delivery.zip || 'N/A');
        html += '</div></div>';
    }
    
    if (order.payment) {
        html += '<div class="order-section">';
        html += '<h3>Информация об оплате 💳</h3>';
        html += '<div class="info-grid">';
        html += infoItem('Транзакция', order.payment.transaction || 'N/A');
        html += infoItem('Валюта', order.payment.currency || 'N/A');
        html += infoItem('Провайдер', order.payment.provider || 'N/A');
        html += infoItem('Банк', order.payment.bank || 'N/A');
        html += infoItem('Общая сумма', formatPrice(order.payment.amount, order.payment.currency));
        html += infoItem('Доставка', formatPrice(order.payment.delivery_cost, order.payment.currency));
        html += infoItem('Товары', formatPrice(order.payment.goods_total, order.payment.currency));
        html += infoItem('Таможня', formatPrice(order.payment.custom_fee, order.payment.currency));
        html += '</div></div>';
    }

    html += '<div class="order-section">';
    html += '<h3>Товары 🛍️</h3>';
    
    if (order.items && Array.isArray(order.items) && order.items.length > 0) {
        html += '<div class="items-list">';
        order.items.forEach((item, index) => {
            html += createItemCard(item, index);
        });
        html += '</div>';
    } else {
        html += '<div class="empty-state"><p>Товары отсутствуют</p></div>';
    }
    
    html += '</div>';
    
    resultDiv.innerHTML = html;
    resultDiv.classList.add('show');
    
    resultDiv.scrollIntoView({ behavior: 'smooth', block: 'start' });
    resultDiv.classList.add('order-found');
    
    setTimeout(() => {
        resultDiv.style.opacity = '1';
    }, 100);
}

function createItemCard(item, index) {
    return `
        <div class="item-card">
            <div class="item-header">
                <span class="item-number">#${index + 1}</span>
                <span class="item-name">${item.name || 'Без названия'}</span>
                <span class="item-brand">${item.brand || ''}</span>
            </div>
            <div class="item-grid">
                ${infoItem('Цена', formatPrice(item.price, 'RUB'))}
                ${infoItem('Скидка', item.sale ? item.sale + '%' : 'Нет')}
                ${infoItem('Итого', formatPrice(item.total_price, 'RUB'))}
                ${infoItem('Размер', item.size || 'N/A')}
                ${infoItem('Статус', getStatusText(item.status))}
                ${infoItem('Артикул', item.chrt_id || 'N/A')}
            </div>
        </div>
    `;
}

function infoItem(label, value) {
    return `
        <div class="info-item">
            <div class="info-label">${label}</div>
            <div class="info-value">${value}</div>
        </div>
    `;
}

function safeDate(dateValue, label) {
    if (!dateValue) return infoItem(label, 'N/A');
    
    let date;
    if (typeof dateValue === 'string') {
        date = new Date(dateValue);
    } else {
        date = new Date(dateValue * 1000);
    }
    
    if (isNaN(date.getTime())) {
        return infoItem(label, 'N/A');
    }
    
    return infoItem(label, date.toLocaleString('ru-RU', {
        year: 'numeric',
        month: 'long',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
    }));
}

function formatPrice(amount, currency = 'RUB') {
    if (amount == null) return 'N/A';
    return new Intl.NumberFormat('ru-RU', {
        style: 'currency',
        currency: currency || 'RUB',
        minimumFractionDigits: 0
    }).format(amount);
}

function getStatusText(status) {
    const statusMap = {
        202: 'Выполнен',
        201: 'Ожидает оплаты',
        200: 'Ожидает подтверждения',
        199: 'Отменен'
    };
    return statusMap[status] || status || 'Неизвестно';
}

function displayError(message) {
    const resultDiv = document.getElementById('result');
    resultDiv.innerHTML = `
        <div class="error">
            ❌ ${message}
            <button onclick="clearResults()" class="btn-clear" style="float: right; margin-top: 10px;">Очистить</button>
        </div>
    `;
    resultDiv.classList.add('show');
    resultDiv.scrollIntoView({ behavior: 'smooth', block: 'start' });
}

function showLoading() {
    const resultDiv = document.getElementById('result');
    resultDiv.innerHTML = `
        <div class="loading">
            <div class="spinner"></div>
            <p>Загрузка...</p>
        </div>
    `;
    resultDiv.classList.add('show');
}

function hideLoading() {
    const resultDiv = document.getElementById('result');
    const loading = resultDiv.querySelector('.loading');
    if (loading) {
        loading.remove();
    }
}

function clearResults() {
    const resultDiv = document.getElementById('result');
    resultDiv.innerHTML = '';
    resultDiv.classList.remove('show');
}

// Уведомления
function showNotification(message, type = 'info') {
    // Простая реализация уведомления
    const notification = document.createElement('div');
    notification.className = `notification notification-${type}`;
    notification.textContent = message;
    notification.style.cssText = `
        position: fixed;
        top: 20px;
        right: 20px;
        padding: 12px 20px;
        border-radius: 6px;
        color: white;
        font-weight: 500;
        z-index: 1000;
        transform: translateX(300px);
        transition: transform 0.3s ease;
    `;
    
    if (type === 'error') {
        notification.style.background = '#e74c3c';
    } else {
        notification.style.background = '#3498db';
    }
    
    document.body.appendChild(notification);
    
    setTimeout(() => {
        notification.style.transform = 'translateX(0)';
    }, 100);
    
    setTimeout(() => {
        notification.style.transform = 'translateX(300px)';
        setTimeout(() => {
            document.body.removeChild(notification);
        }, 300);
    }, 3000);
}

document.addEventListener('keydown', function(e) {
    if (e.key === 'Enter' && document.getElementById('orderId') === document.activeElement) {
        searchOrder();
    }
    
    if (e.key === 'Escape') {
        clearResults();
    }
});
