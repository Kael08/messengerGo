-- +goose Down
-- Удаление индекса
DROP INDEX IF EXISTS idx_messages_chat_id;

-- Удаление таблиц (messages удалится первым из-за зависимости)
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS chats;

