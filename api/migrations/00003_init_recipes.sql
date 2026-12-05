-- +goose Up
-- Рецепты
CREATE TABLE recipes (
    id bigint GENERATED ALWAYS AS IDENTITY,
    name varchar(100) NOT NULL UNIQUE,
    description text,
    instructions jsonb,
    cooking_time integer,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    updated_at timestamptz,
    PRIMARY KEY (id)
);
COMMENT ON TABLE recipes IS 'Рецепты';
COMMENT ON COLUMN recipes.description IS 'Описание блюда';
COMMENT ON COLUMN recipes.instructions IS 'Инструкция по приготовлению';
COMMENT ON COLUMN recipes.cooking_time IS 'Время приготовления (в минутах)';

-- Ограничение времени готовки рецепта
ALTER TABLE recipes 
ADD CONSTRAINT chk_recipes_time CHECK (cooking_time > 0);

-- Привязка тригера для обновления
CREATE TRIGGER trg_recipes_updated_at BEFORE
UPDATE ON recipes FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Ингредиенты в рецепте
CREATE TABLE recipes_products (
    recipe_id bigint NOT NULL,
    product_id bigint NOT NULL,
    count numeric(10, 4) NOT NULL,
    PRIMARY KEY (recipe_id, product_id)
);
COMMENT ON COLUMN recipes_products.count IS 'Количество на одну порцию';

-- Ограничение количества ингредиентов в рецепте
ALTER TABLE recipes_products 
ADD CONSTRAINT chk_rp_count CHECK (count > 0);

-- Внешние ключи
ALTER TABLE recipes_products 
ADD CONSTRAINT FK_products_TO_recipes_products FOREIGN KEY (product_id) REFERENCES products (id);
ALTER TABLE recipes_products 
ADD CONSTRAINT FK_recipes_TO_recipes_products FOREIGN KEY (recipe_id) REFERENCES recipes (id);


-- Функция для обновления даты при обновлении продуктов в рецепте
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION touch_recipe_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE recipes
    SET updated_at = NOW()
    WHERE id = COALESCE(NEW.recipe_id, OLD.recipe_id); 
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER trg_recipes_products_touch
AFTER INSERT OR UPDATE OR DELETE ON recipes_products
FOR EACH ROW EXECUTE FUNCTION touch_recipe_updated_at();

-- +goose Down
DROP TABLE recipes_products, recipes;
DROP FUNCTION touch_recipe_updated_at();