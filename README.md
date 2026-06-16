# Whiteboard Collaboration App — Установка и запуск

## Предварительные требования

Для запуска проекта необходимы:

| Инструмент | Версия | Назначение |
|-----------|--------|-----------|
| **Docker Desktop** | 24+ | Контейнеризация (включает docker compose) |
| **Go** | 1.22+ | Компиляция backend (опционально, если запускаете через Docker) |
| **Node.js** | 20+ | Сборка frontend (опционально, если запускаете через Docker) |

---

## Способ 1: Docker Compose (рекомендуемый)

Это самый простой способ — всё разворачивается одной командой.

### 1. Установите Docker Desktop

Скачайте и установите: https://www.docker.com/products/docker-desktop/

После установки перезапустите компьютер и убедитесь, что Docker запущен:

```bash
docker --version
docker compose version
```

### 2. Настройте переменные окружения

```bash
cd whiteboard-app
cp .env.example .env
```

Отредактируйте `.env` — обязательно измените:

```env
# Обязательно! Используйте длинную случайную строку
JWT_SECRET=your-super-secret-random-string-at-least-32-chars

# Для Active Directory (если используете)
LDAP_HOST=ldap.yourcompany.com
LDAP_BASE_DN=DC=yourcompany,DC=com
LDAP_BIND_DN=CN=serviceaccount,OU=Service,DC=yourcompany,DC=com
LDAP_BIND_PASSWORD=your-ldap-password

# Для отправки email (восстановление пароля, приглашения)
SMTP_HOST=smtp.yourcompany.com
SMTP_PORT=587
SMTP_USER=noreply@yourcompany.com
SMTP_PASSWORD=your-smtp-password
SMTP_FROM=noreply@yourcompany.com
```

### 3. Запустите

```bash
docker compose up -d --build
```

Приложение будет доступно:
- **Frontend:** http://localhost
- **Backend API:** http://localhost/api/health
- **MinIO Console:** http://localhost:9001 (minioadmin / minioadmin)

### 4. Остановите

```bash
docker compose down
```

Для полного сброса (удаление данных):
```bash
docker compose down -v
```

---

## Способ 2: Локальная разработка (без Docker)

### 1. Установите Go

Скачайте: https://go.dev/dl/

Проверьте:
```bash
go version
```

### 2. Установите Node.js

Скачайте LTS: https://nodejs.org/

Проверьте:
```bash
node --version
npm --version
```

### 3. Запустите PostgreSQL, Redis, MinIO

Можно через Docker (только инфраструктуру):

```bash
docker compose up -d postgres redis minio
```

Или установите локально:
- PostgreSQL 16: https://www.postgresql.org/download/
- Redis 7: https://redis.io/download (или WSL на Windows)
- MinIO: https://min.io/download

### 4. Настройте переменные

```bash
cp .env.example .env
# Отредактируйте .env, укажите подключение к локальным сервисам
```

### 5. Запустите Backend

```bash
cd backend
go mod tidy
go run cmd/server/main.go
```

Сервер запустится на http://localhost:8080

### 6. Запустите Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend запустится на http://localhost:5173 (с прокси /api → localhost:8080)

---

## Способ 3: Установка на сервер (production)

### 1. Подготовьте сервер

Требования:
- Linux (Ubuntu 22.04+ / Debian 12+)
- 2+ CPU, 4+ GB RAM
- Docker + Docker Compose

```bash
# Установите Docker
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER

# Выйдите и зайдите снова
docker --version
docker compose version
```

### 2. Загрузите проект на сервер

```bash
git clone <your-repo-url> /opt/whiteboard-app
cd /opt/whiteboard-app
```

### 3. Настройте production-параметры

Создайте `.env`:

```env
# Безопасность
JWT_SECRET=<генерируйте: openssl rand -hex 32>
APP_URL=https://whiteboard.yourcompany.com

# База данных — смените пароль!
DATABASE_URL=postgres://whiteboard:STRONG_PASSWORD_HERE@postgres:5432/whiteboard?sslmode=disable

# MinIO — смените пароль!
S3_ACCESS_KEY=minio-strong-access-key
S3_SECRET_KEY=minio-strong-secret-key

# LDAP (если нужен)
LDAP_HOST=dc.yourcompany.com
LDAP_PORT=636
LDAP_BASE_DN=DC=yourcompany,DC=com
LDAP_BIND_DN=CN=whiteboard-svc,OU=ServiceAccounts,DC=yourcompany,DC=com
LDAP_BIND_PASSWORD=your-ldap-svc-password
LDAP_USE_SSL=true

# SMTP
SMTP_HOST=smtp.yourcompany.com
SMTP_PORT=587
SMTP_USER=whiteboard@yourcompany.com
SMTP_PASSWORD=your-smtp-password
SMTP_FROM=whiteboard@yourcompany.com
```

### 4. Настройте SSL

Поместите SSL-сертификат в `nginx/ssl/`:

```bash
# С Let's Encrypt:
sudo apt install certbot
sudo certbot certonly --standalone -d whiteboard.yourcompany.com

# Скопируйте сертификаты
cp /etc/letsencrypt/live/whiteboard.yourcompany.com/fullchain.pem nginx/ssl/cert.pem
cp /etc/letsencrypt/live/whiteboard.yourcompany.com/privkey.pem nginx/ssl/key.pem
```

Раскомментируйте HTTPS-блок в `nginx/nginx.conf`.

### 5. Запустите

```bash
docker compose up -d --build
```

### 6. Настройте автозапуск

```bash
# Docker Compose уже перезапускает контейнеры (restart: unless-stopped)
# Для обновления:
docker compose pull
docker compose up -d --build
```

---

## Первый запуск

После запуска приложения:

1. Откройте http://localhost (или ваш URL)
2. Нажмите **«Регистрация»**
3. Заполните имя, email, пароль
4. Автоматически создастся личный workspace «My Workspace»
5. Создайте доску и начните рисовать

### Включение 2FA

1. Зайдите в **Настройки** → **Безопасность**
2. Нажмите **«Включить 2FA»**
3. Отсканируйте QR-код в Google Authenticator / Authy
4. Введите 6-значный код для подтверждения
5. Сохраните recovery-коды в безопасном месте

### Подключение Active Directory

1. В `.env` заполните параметры `LDAP_*`
2. Перезапустите: `docker compose restart backend`
3. На странице входа появится кнопка **«Войти через Active Directory»**

### Приглашение пользователей

1. Откройте workspace
2. Нажмите **«Пригласить»**
3. Введите email и выберите роль (admin/editor/viewer)
4. Пользователь получит ссылку для присоединения

---

## Устранение неполадок

| Проблема | Решение |
|----------|---------|
| `docker compose up` падает | Убедитесь, что Docker Desktop запущен |
| Порт 80 занят | Измените порт в docker-compose.yml: `"8080:80"` |
| Ошибка миграции БД | `docker compose down -v && docker compose up -d --build` |
| Frontend не подключается к API | Проверьте APP_URL в .env и nginx.conf |
| LDAP не работает | Проверьте связность: `docker exec -it backend sh -c "nc -zv $LDAP_HOST $LDAP_PORT"` |
| Email не отправляется | Проверьте SMTP-параметры, без них сброс пароля выводится в лог |
