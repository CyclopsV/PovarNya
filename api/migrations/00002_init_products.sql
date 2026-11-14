-- +goose Up
CREATE TABLE products (
    id bigint GENERATED ALWAYS AS IDENTITY,
    name varchar(100) NOT NULL UNIQUE,
    calories numeric(8, 2),
    barcode varchar(20),
    unit_id bigint NOT NULL,
    unit_weight numeric(6, 2),
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz,
    PRIMARY KEY (id)
);
COMMENT ON TABLE products IS 'Продукты';
COMMENT ON COLUMN products.calories IS 'Энергетическая ценность для 100 г/мл';
COMMENT ON COLUMN products.barcode IS 'Штрих-код';
COMMENT ON COLUMN products.unit_id IS 'Единицы измерений';
COMMENT ON COLUMN products.unit_weight IS 'Вес одной штуки в граммах';

-- Внешний ключ
ALTER TABLE products
ADD CONSTRAINT FK_units_TO_products FOREIGN KEY (unit_id) REFERENCES units (id);

-- Ограничение калорий
ALTER TABLE products
ADD CONSTRAINT chk_products_calories CHECK (calories >= 0);
-- Ограничение веса штуки
ALTER TABLE products
ADD CONSTRAINT chk_products_unit_weight CHECK (unit_weight > 0);

-- Индекс 
CREATE INDEX idx_products_barcode ON products (barcode) WHERE barcode IS NOT NULL;

-- +goose StatementBegin
-- Тригер для автоматического обновления даты обновления 
CREATE OR REPLACE FUNCTION set_updated_at() 
RETURNS TRIGGER AS $$ 
BEGIN 
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Привязка тригера к products
CREATE TRIGGER trg_products_updated_at BEFORE
UPDATE ON products FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
DROP TABLE products;
DROP FUNCTION set_updated_at();