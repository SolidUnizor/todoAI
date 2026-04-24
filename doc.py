from docx import Document
from docx.shared import Pt, Inches
from docx.enum.text import WD_ALIGN_PARAGRAPH

doc = Document()

# 🎨 Настройка стилей
style = doc.styles['Normal']
style.font.name = 'Segoe UI'
style.font.size = Pt(11)

# 📝 Заголовок и описание
doc.add_heading('🧠 Интеллектуальный менеджер задач с LLM-ассистентом', level=0)
doc.add_paragraph(
    'Современное веб-приложение для управления задачами, где искусственный интеллект выступает в роли персонального продуктивного помощника. '
    'Приложение позволяет не только создавать, фильтровать и отслеживать задачи, но и делегировать рутинную аналитику нейросети: автоматическую категоризацию, '
    'декомпозицию сложных дел, умное назначение приоритетов и генерацию естественно-языковых сводок по рабочей нагрузке.'
)

# ✅ Реализованный функционал
doc.add_heading('✅ Реализованный функционал', level=1)
doc.add_paragraph('Полностью покрывает техническое задание. Все пользовательские истории (US-1 – US-6) реализованы и готовы к использованию:')

table1 = doc.add_table(rows=1, cols=3)
table1.style = 'Table Grid'
for i, text in enumerate(['ID', 'Функция', 'Реализация']):
    table1.rows[0].cells[i].text = text
data1 = [
    ['US-1', 'CRUD задач', 'Создание, чтение, обновление, удаление. Валидация полей, автогенерация UUID, автоматическая простановка created_at / updated_at.'],
    ['US-2', 'Фильтрация и поиск', 'Комбинируемые серверные фильтры по статусу, приоритету и сроку. Полнотекстовый поиск через PostgreSQL to_tsvector + GIN-индексы.'],
    ['US-3', 'LLM: Умная категоризация', 'LLM анализирует контекст задачи и возвращает предложенный тег.'],
    ['US-4', 'LLM: Декомпозиция', 'Сложная задача автоматически разбивается на 2–4 выполнимые подзадачи.'],
    ['US-5', 'LLM: Предложение приоритета', 'ИИ оценивает срочность на основе смысла описания и дедлайна.'],
    ['US-6', 'LLM: Сводка нагрузки', 'Генерация аналитики: просроченные задачи, дедлайны, приоритеты и рекомендации.'],
    ['🖥 UI', 'Интерфейс', 'Минималистичный SPA на HTMX + Alpine.js. Асинхронные вызовы к LLM с индикаторами загрузки.']
]
for row_data in data1:
    row = table1.add_row().cells
    for i, text in enumerate(row_data):
        row[i].text = text

# 🛠 Технологический стек
doc.add_heading('🛠 Технологический стек', level=1)
table2 = doc.add_table(rows=1, cols=3)
table2.style = 'Table Grid'
for i, text in enumerate(['Слой', 'Технология', 'Обоснование']):
    table2.rows[0].cells[i].text = text
data2 = [
    ['Язык', 'Go 1.22+', 'Строгая типизация, высокая конкурентность, нативная работа с JSON/HTTP'],
    ['Веб-фреймворк', 'Echo v4', 'Легковесный, встроенные middleware, удобное роутинг и кастомная обработка ошибок'],
    ['База данных', 'PostgreSQL 15 + pgx/v5', 'Нативный пул соединений, поддержка полнотекстового поиска, ACID-гарантии'],
    ['LLM-интеграция', 'OpenAI / Anthropic / Ollama', 'Абстракция через интерфейс, factory pattern, поддержка облачных и локальных моделей'],
    ['Фронтенд', 'HTMX + Alpine.js', 'Zero-build стек, минимальный JS, идеальная совместимость с Go, реактивный UX']
]
for row_data in data2:
    row = table2.add_row().cells
    for i, text in enumerate(row_data):
        row[i].text = text

# 📦 Настройка и запуск
doc.add_heading('📦 Настройка и запуск', level=1)
doc.add_paragraph('Приложение готово к запуску как локально, так и в контейнерах.')

doc.add_heading('1. Предварительные требования', level=2)
doc.add_paragraph('Go 1.22 или новее', style='List Bullet')
doc.add_paragraph('Docker & Docker Compose', style='List Bullet')
doc.add_paragraph('API-ключ провайдера LLM (или запущенный локально Ollama)', style='List Bullet')

doc.add_heading('2. Пошаговый запуск', level=2)
doc.add_paragraph('1. Скачивание зависимостей: make setup')
doc.add_paragraph('2. Запуск PostgreSQL: make up')
doc.add_paragraph('3. Применение миграций: make migrate-up')
doc.add_paragraph('4. Запуск приложения: make run')
doc.add_paragraph('Откройте [http://localhost:8080](http://localhost:8080) в браузере.')

# ⚙️ Переменные окружения
doc.add_heading('⚙️ Переменные окружения', level=1)
doc.add_paragraph('Создайте файл .env в корне репозитория:')
env_vars = [
    '# --- База данных ---',
    'DB_HOST=localhost', 'DB_PORT=5432', 'DB_USER=postgres', 'DB_PASS=postgres', 'DB_NAME=todoai',
    '# --- LLM Провайдер ---',
    'LLM_PROVIDER=openai',
    '# OpenAI', 'OPENAI_API_KEY=sk-proj-...',
    '# Anthropic', 'ANTHROPIC_API_KEY=sk-ant-...',
    '# Ollama', 'OLLAMA_BASE_URL=http://localhost:11434/api', 'OLLAMA_MODEL=llama3.1'
]
for line in env_vars:
    p = doc.add_paragraph(line, style='No Spacing')
    p.runs[0].font.name = 'Consolas'
    p.runs[0].font.size = Pt(10)

# 🏗 Архитектура
doc.add_heading('🏗 Архитектура и ключевые решения', level=1)
doc.add_paragraph('Clean Architecture: Чёткое разделение на слои: Domain → Repository → Service → Handler.', style='List Number')
doc.add_paragraph('Устойчивость к отказам: Все вызовы LLM обёрнуты в context.WithTimeout. При таймауте срабатывает детерминированный fallback.', style='List Number')
doc.add_paragraph('Промпт-инжиниринг: Системные роли, строгий JSON-формат вывода, автоматическая очистка от markdown.', style='List Number')
doc.add_paragraph('Производительность БД: pgxpool с лимитами, GIN-индексы для полнотекстового поиска.', style='List Number')
doc.add_paragraph('Zero-Build Frontend: Отказ от сборщиков в пользу HTMX/Alpine.js.', style='List Number')

# 📡 Справочник API
doc.add_heading('📡 Справочник API (кратко)', level=1)
table3 = doc.add_table(rows=1, cols=3)
table3.style = 'Table Grid'
for i, text in enumerate(['Метод', 'Путь', 'Описание']):
    table3.rows[0].cells[i].text = text
data3 = [
    ['GET', '/api/v1/tasks', 'Список задач (фильтры: status, priority, search, limit, offset)'],
    ['POST', '/api/v1/tasks', 'Создание новой задачи'],
    ['GET/PUT/DELETE', '/api/v1/tasks/:id', 'Получение/Обновление/Удаление задачи по ID'],
    ['POST', '/api/v1/tasks/:id/categorize', 'Запрос категории от LLM'],
    ['POST', '/api/v1/tasks/:id/decompose', 'Запрос декомпозиции'],
    ['POST', '/api/v1/tasks/:id/priority', 'Запрос приоритета'],
    ['GET', '/api/v1/tasks/summary', 'Генерация сводки нагрузки']
]
for row_data in data3:
    row = table3.add_row().cells
    for i, text in enumerate(row_data):
        row[i].text = text

# ⚠️ Ограничения
doc.add_heading('⚠️ Известные ограничения', level=1)
doc.add_paragraph('Аутентификация: Не реализована в рамках MVP (планируется JWT/OAuth2 в версии 2.0).', style='List Bullet')
doc.add_paragraph('LLM Rate Limiting: Отсутствует exponential backoff, при превышении лимитов срабатывает fallback.', style='List Bullet')
doc.add_paragraph('Тесты: Интеграционные тесты вынесены в отдельный этап.', style='List Bullet')

# 🚀 Планы
doc.add_heading('🚀 Планы на развитие', level=1)
plans = [
    'Асинхронная очередь (RabbitMQ/Redis) для фоновой обработки тяжелых LLM-запросов.',
    'Система ролей и доступов (JWT + RBAC).',
    'Кэширование результатов одинаковых LLM-запросов.',
    'Полное покрытие тестами (>80% coverage) и OpenAPI документация.'
]
for plan in plans:
    doc.add_paragraph(plan, style='List Number')

doc.save('README.docx')
print("✅ README.docx успешно создан!")