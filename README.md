Если таблица не создалась с первого раза:
- docker compose down -v
- docker compose up

Зайти в контейнер с постгрес
- docker exec -it linksdb psql -U linksuser -d linksdb

Проверить создание таблицы
- \d links