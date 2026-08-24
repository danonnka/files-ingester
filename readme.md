### ✅ file-ingester 

file-ingester — это микросервисная система для приема и обработки файлов, реализованная на Go.

Сервисы системы:

* file-adapter — отслеживает директорию с файлами с помошью notify, и отправляет содержимое на оркестратор

* orchestrator — принимает данные post-запросы, отправляет полученные данные в Kafka

* kafka - брокер сообщения 

* парсеры - Kafka-консюмеры, которые читают сообщения из топика и сохраняют данные в PostgreSQL.

* generator (опционально) — генерирует тестовые файлы


запуск через Makefile + Docker
---
### 🧠 Архитектура
#### file-adapter (producer):

* Отслеживает директорию `data/` через notify (библиотека github.com/rjeczalik/notify)

* Использует системное событие IN_CLOSE_WRITE — файл считается готовым только после того, как он был закрыт после записи

* Валидирует файл (json/txt, размер < 2MB)

* Отправляет содержимое файла в виде []byte на HTTP-сервер оркестратора

* При успехе перемещает файл в `archive/`

* При ошибке перемещает файл в `drop/`

#### Оркестратор:

* Принимает post запросы с данными в виде []byte

* Отправляет данные в Kafka

#### Парсеры (consumers):

* Получают данные из Kafka из нужного топика и записывают их в базу данных.

#### Генератор (опционально):

* Генерирует тестовые JSON-файлы в папку `data/` с заданным интервалом

---

### 🚀 Быстрый старт через Makefile для ubuntu

🐳 Kafka setup

1️⃣   Запуск Kafka и PostgreSQL:
cd в папку где докер файл
```sudo docker compose up -d```

2️⃣ Создание топика:

``` 
 sudo docker exec kafka /opt/kafka/bin/kafka-topics.sh \
  --bootstrap-server localhost:9092 \
  --create \
  --topic test-topic \
  --partitions 1 \
  --replication-factor 1
  ```

3️⃣ Создание и запуск prometheus и grafana 

```sudo docker compose -f docker-compose.monitoring.yml up -d```

💡 Если контейнеры уже были созданы, перезапустите:

```sudo docker compose -f docker-compose.monitoring.yml restart```

### 🚀 Запуск приложения
#### Тестовый запуск (с генератором файлов): ```make run-demo```

запуск
```make run```

остановка всех сервисов:
```make stop```

Очистка собранных бинарных файлов и логов:
```make clean```
напрягает логалхост
### 📊 Мониторинг
Prometheus	http://localhost:9090	

Grafana	http://localhost:3000

Метрики file-adapter http://localhost:9100/metrics

Метрики generator http://localhost:9101/metrics

### 📁 Логи
Все логи пишутся в папку logs/:


### 📌 Схему работы (diagram)

![read-write2.png](repo/images/read-write2.png)


### 🔧 Graceful Shutdown
#### Все сервисы поддерживают graceful shutdown:

* При получении SIGTERM/SIGINT завершают текущую обработку

* HTTP-сервер обрабатывает текущий запрос, после чего закрывается (таймаут 5 секунд)

* Kafka парсер закрывает соединение

* File-adapter ожидает завершения обработки всех файлов (таймаут 30 секунд), а также корректно закрывает watcher через notify.Stop().


### 🎯 Технологии
* Go — основной язык разработки

* Kafka (franz-go) — брокер сообщений

* PostgreSQL / GORM — хранение данных парсеров (ORM)

* Prometheus (client_golang) — сбор метрик

* Grafana — визуализация метрик

*  Docker / Docker Compose — контейнеризация (Kafka, PostgreSQL, Prometheus, Grafana)

* Makefile — автоматизация сборки и запуска
