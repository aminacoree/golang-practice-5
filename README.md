# Endpoints

- `GET /users`
  - Пагинация через `limit` и `offset`
  - Фильтры:
    - `id`
    - `name`
    - `email`
    - `gender`
    - `birth_date` в формате `YYYY-MM-DD`
  - Сортировка через `order_by`
  - Примеры:
    - `GET /users?limit=5&offset=0`
    - `GET /users?limit=5&offset=5&order_by=-name`
    - `GET /users?name=ami&email=example&limit=3&offset=0&order_by=birth_date:asc`
    - `GET /users?id=1&gender=female&birth_date=2001-01-12&limit=10&offset=0`

- `GET /users/common-friends`
  - Возвращает общих друзей двух пользователей
  - Query params:
    - `user_id`
    - `other_user_id`
  - Пример:
    - `GET /users/common-friends?user_id=1&other_user_id=2`
