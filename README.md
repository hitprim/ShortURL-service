# 🔗 Go URL Shortener

Простой сервис **сокращения ссылок**, написанный на **Go**.  
Позволяет создавать короткие ссылки, автоматически перенаправлять на оригинальный URL и отслеживать статистику переходов.

# Запуск
``` docker compose up --build ```
## После запуска:
### API: 
``` http://localhost:8080 ```

# Работа с API

## Создать короткую ссылку
```POST /createurl```

### Body

```json
 {
   "long_url": "https://google.com",
   "short_url": "google"
 }
```
### Ответ
```{
    "Short URL created successfully!": "http://localhost:8080/google",
    "Status": 201
   }
```

## Перейти по короткой ссылке
```GET /{short_url}```

### Пример:

```http://localhost:8080/google```

### Сервер выполнит 301 redirect на:
```https://google.com```

### Также увеличится счётчик hits.

## Получить статистику
```GET /stats/{short_url}```

### Ответ:

```{
  "short_url": "google",
  "long_url": "https://google.com",
  "created_at": "2026-03-05T10:20:00Z",
  "hits": 15
}
```
