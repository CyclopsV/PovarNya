-- +goose Up

-- Создание таблицы для хранения единиц измерений
CREATE TABLE units (
    id bigint GENERATED ALWAYS AS IDENTITY,
    name varchar(100) NOT NULL UNIQUE,
    alias varchar(10),
    PRIMARY KEY (id)
);
COMMENT ON TABLE units IS 'Единицы измерений';
COMMENT ON COLUMN units.alias IS 'Сокращение названия';


-- Базовое наполнение
INSERT INTO units (name, alias) VALUES 
    ('грамм', 'г'),
    ('миллилитр', 'мл'),
    ('штука', 'шт');

-- +goose Down

-- Удаление таблицы для хранения единиц измерений
DROP TABLE units;