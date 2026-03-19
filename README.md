# passKeep

**passKeep** — безопасная и быстрая система для хранения паролей на языке **Go**.  
Проект состоит из серверной части и консольного клиента (CLI) для удобного управления учетными данными.

---

## Основные возможности

- **Zero-Knowledge хранилище**: данные шифруются на клиенте, сервер ничего не видит.
- **CLI-интерфейс**: управлять паролями прямо из терминала.
- **Миграции базы данных**: поддержка версионирования схемы БД.

---

## Авторизация

___

### Регистрация – `register`

Создает нового пользователя и локально сохраняет **access** и **refresh токены** в KeyChain системы.

**Пример использования:**
```
./passkeep register [user_login] [password]
```
___


### Авторизация – `login`

Вход в систему существующего пользователя. Обновляет локальные токены.


**Пример использования:**
```
./passkeep login [user_login] [password]
```
___

### Обновление токена – `refresh`

Обновляет access_token с помощью сохраненного refresh_token.
***Не требует аргументов.***

**Пример использования:**
```
./passkeep refresh
```
___

## Управление ключами

___

### Добавление новой записи – `add`

Создает новую запись в хранилище.

**Подкоманды:**
- Пароль/аккаунт – credential
```
./passkeep add credential [title] [login] [password] [site(optional)] [note(optional)]
```

- Банковская карта – card
```
./passkeep add card [title] [number] [expDate] [cvv] [holder(optional)] [bank(optional)] [note(optional)]
```

- Текстовая заметка – text
```
./passkeep add text [title] [text] [note(optional)]
```

- Файл – file
```
./passkeep add file [title] [filePath] [note(optional)]
```

___

### Список записей – `list`


Выводит все записи или фильтрует по типу.

```
./passkeep list [type(optional)]
```

___

### Получение записи – `get`


Показывает полные данные конкретной записи по её UUID.

```
./passkeep get [key_uuid]
```

___

### Удаление записи – `delete`


Удаляет запись по её UUID.

```
./passkeep delete [key_uuid]
```

___

### Удаление записи – `delete`


Удаляет запись по её UUID.

```
./passkeep delete [key_uuid]
```