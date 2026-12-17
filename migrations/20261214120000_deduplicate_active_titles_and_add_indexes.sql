-- +goose Up
-- Схлопываем дубликаты активных задач: оставляем задачу с минимальным id,
-- остальные переименовываем, добавляя их id в конец заголовка.
WITH duplicates AS (
    SELECT id,
           ROW_NUMBER() OVER (PARTITION BY user_id, title ORDER BY id) AS copy_no
    FROM tasks
    WHERE done = false
)
UPDATE tasks
SET title = tasks.title || '_' || tasks.id
FROM duplicates
WHERE tasks.id = duplicates.id
  AND duplicates.copy_no > 1;

CREATE INDEX tasks_user_id_idx ON tasks (user_id);

CREATE UNIQUE INDEX tasks_user_id_title_active_unique_idx
    ON tasks (user_id, title)
    WHERE done = false;

-- +goose Down
DROP INDEX tasks_user_id_title_active_unique_idx;
DROP INDEX tasks_user_id_idx;

-- Переименование дубликатов необратимо: старые заголовки нигде не сохраняются.
