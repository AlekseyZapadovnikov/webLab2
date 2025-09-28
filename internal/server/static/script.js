// Находим элементы страницы
const form = document.getElementById('form');
const tableBody = document.querySelector('#results tbody');
const canvas = document.getElementById('canvas');
const ctx = canvas.getContext('2d');
const yInput = document.getElementById('y');
const xCheckboxes = document.querySelectorAll('input[name="x"]');
const rRadios = document.querySelectorAll('input[name="r"]');

// Параметры отображения
const scale = 30;
const ox = canvas.width / 2;
const oy = canvas.height / 2;

// --- ИЗМЕНЕНИЕ №1: Инициализируем историю данными с сервера ---
// Мы берем данные, которые "впечатал" сервер в HTML, или создаем пустой массив, если их нет.
let pointsHistory = typeof serverRenderedHistory !== 'undefined' ? serverRenderedHistory : [];

// Нормализует строковое представление числа
function normalizeNumStr(s) {
    return s.replace(',', '.').trim();
}

// Рисует область на графике
function drawArea(r) {
    ctx.clearRect(0, 0, canvas.width, canvas.height);

    // Рисуем оси и метки
    ctx.strokeStyle = 'black';
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(0, oy); ctx.lineTo(canvas.width, oy); // Ось X
    ctx.moveTo(ox, 0); ctx.lineTo(ox, canvas.height); // Ось Y
    ctx.stroke();
    ctx.fillStyle = 'black';
    ctx.beginPath();
    ctx.moveTo(canvas.width - 10, oy - 5); ctx.lineTo(canvas.width, oy); ctx.lineTo(canvas.width - 10, oy + 5);
    ctx.closePath();
    ctx.fill();
    ctx.beginPath();
    ctx.moveTo(ox - 5, 10); ctx.lineTo(ox, 0); ctx.lineTo(ox + 5, 10);
    ctx.closePath();
    ctx.fill();
    ctx.font = '12px Arial';
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    if (r > 0) {
        ["-R", "-R/2", "R/2", "R"].forEach(label => {
            const val = label.replace('R', r).replace('/', '/');
            const numVal = eval(val);
            ctx.fillText(label, ox + numVal * scale, oy + 15);
            ctx.fillText(label, ox - 15, oy - numVal * scale);
        });
    }

    if (isNaN(r) || r <= 0) return;

    // Рисуем фигуры
    ctx.fillStyle = 'rgba(51, 153, 255, 0.5)';

    // 1) Треугольник в I четверти
    ctx.beginPath();
    ctx.moveTo(ox, oy);
    ctx.lineTo(ox + r * scale, oy);
    ctx.lineTo(ox, oy - r * scale);
    ctx.closePath();
    ctx.fill();

    // 2) Квадрат в IV четверти
    ctx.fillRect(ox, oy, r * scale, r * scale);

    // 3) Четверть круга в III четверти
    ctx.beginPath();
    ctx.moveTo(ox, oy);
    ctx.arc(ox, oy, (r / 2) * scale, Math.PI, Math.PI / 2, true);
    ctx.closePath();
    ctx.fill();
}

// Рисует точки из истории, которые соответствуют текущему R
function drawPoints() {
    const rValInput = document.querySelector('input[name="r"]:checked');
    if (!rValInput) return; // Если R не выбран, ничего не рисуем
    const rVal = parseFloat(rValInput.value);

    if (isNaN(rVal) || rVal <= 0) return;

    pointsHistory.forEach(item => {
        // Рисуем точку только если ее R совпадает с текущим выбранным R
        if (parseFloat(item.r) === rVal) {
            ctx.beginPath();
            ctx.arc(ox + item.x * scale, oy - item.y * scale, 3, 0, 2 * Math.PI);
            ctx.fillStyle = item.hit ? 'green' : 'red';
            ctx.fill();
        }
    });
}

// Добавляет одну новую строку в таблицу (вместо полной перерисовки)
function addRowToTable(item) {
    const row = document.createElement('tr');
    row.innerHTML = `
        <td>${item.x}</td>
        <td>${item.y}</td>
        <td>${item.r}</td>
        <td>${item.hit ? 'Да' : 'Нет'}</td>
        <td>${item.currentTime}</td>
        <td>${item.execTime}</td>
    `;
    tableBody.appendChild(row);
}


// Центральная функция для отправки запроса
function sendRequest(xVal, yVal, rVal) {
    const yNum = parseFloat(yVal);
    if (isNaN(yNum) || yVal.trim() === '' || yNum < -3 || yNum > 5) {
        alert('Некорректное значение Y. Введите число в диапазоне (-3; 5).');
        return;
    }

    const params = new URLSearchParams({ x: xVal, y: yVal, r: rVal });
    const url = `http://localhost:8080/check?${params.toString()}`;

    fetch(url, { method: 'GET' })
        .then(response => {
            if (!response.ok) {
                return response.text().then(text => { throw new Error(text || `Ошибка сети: ${response.statusText}`) });
            }
            return response.json();
        })
        .then(data => {
            const newPoint = data[0];
            pointsHistory.push(newPoint); // Добавляем новую точку в локальную историю

            // Вместо полной перерисовки таблицы, просто добавляем новую строку
            addRowToTable(newPoint);

            const r = parseFloat(rVal);
            drawArea(r);      // Перерисовываем область
            drawPoints();     // Рисуем все точки для текущего R
        })
        .catch(error => {
            console.error('Ошибка при отправке GET-запроса:', error);
            alert(`Ошибка запроса: ${error.message}`);
        });
}

// --- ОБРАБОТЧИКИ СОБЫТИЙ ---

// 1. Отправка формы
form.addEventListener('submit', (e) => {
    e.preventDefault();
    const selectedX = document.querySelector('input[name="x"]:checked');
    if (!selectedX) {
        alert('Пожалуйста, выберите значение X.');
        return;
    }
    const selectedR = document.querySelector('input[name="r"]:checked');
    if (!selectedR) {
        alert('Пожалуйста, выберите значение R.');
        return;
    }
    const yVal = normalizeNumStr(yInput.value);
    sendRequest(selectedX.value, yVal, selectedR.value);
});

// 2. Обработчик изменения R для перерисовки графика и точек
rRadios.forEach(radio => {
    radio.addEventListener('change', () => {
        const r = parseFloat(radio.value);
        drawArea(r);
        drawPoints(); // Перерисовываем точки для нового R
    });
});

// 3. Ограничение выбора X
xCheckboxes.forEach(checkbox => {
    checkbox.addEventListener('change', () => {
        if (checkbox.checked) {
            xCheckboxes.forEach(other => {
                if (other !== checkbox) other.checked = false;
            });
        }
    });
});

// --- ИЗМЕНЕНИЕ №2: Улучшенная первоначальная отрисовка ---
window.addEventListener('load', () => {
    // Находим выбранный при загрузке R (если он есть)
    const selectedR = document.querySelector('input[name="r"]:checked');
    const rValue = selectedR ? parseFloat(selectedR.value) : 0;

    // Рисуем и область, и все точки из истории для этого R
    drawArea(rValue);
    drawPoints();
});