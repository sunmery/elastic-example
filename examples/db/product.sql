CREATE DATABASE ecommerce;
CREATE SCHEMA product;
SET search_path to product;

CREATE TYPE product_status AS ENUM (
    'draft',-- 草稿
    'pending_review', -- 待审核
    'active', -- 上架
    'inactive', -- 下架
    'deleted' -- 删除，进入回收站，无法搜索，30天后物理删除
    );

-- 商品表
CREATE TABLE product.products
(
    id            bigserial primary key,
    name          varchar(255)   not null,
    description   text, -- 商品描述
    price         decimal(10, 2) not null,
    status        product_status not null default 'draft',
    merchant_id   uuid           not null,
    category_id   int            not null,
    category_name VARCHAR(100)   not null,
    cover_image   text           not null,
    attributes    jsonb          not null default '{}',
    sales_count   int            not null default 0,
    rating_score  decimal(2, 1)  not null default 0.0,
    created_at    timestamptz    not null default now(),
    updated_at    timestamptz    not null default now(),
    deleted_at    timestamptz    not null default now()
);

-- 商品图片表
CREATE TABLE product.images
(
    id         BIGSERIAL PRIMARY KEY,
    product_id BIGINT       NOT NULL REFERENCES product.products (id) ON DELETE CASCADE,
    url        VARCHAR(500) NOT NULL,
    type       VARCHAR(20)  NOT NULL DEFAULT 'detail', -- cover/detail
    sort_order INTEGER               DEFAULT 0,
    alt_text   TEXT,
    created_at TIMESTAMPTZ           DEFAULT NOW(),

    -- 约束和索引
    UNIQUE (product_id, sort_order),
    CHECK (type IN ('cover', 'detail'))
);

-- 插入商品数据
INSERT INTO product.products (
    name, description, price, status, merchant_id, category_id, category_name, cover_image, attributes, sales_count, rating_score
) VALUES
      (
          '苹果 iPhone 15 Pro Max 256GB 原色钛金属',
          '苹果最新款旗舰手机，搭载A17 Pro芯片，钛金属机身，支持5G网络',
          8999.00,
          'active',
          '550e8400-e29b-41d4-a716-446655440000'::uuid,
          1,
          '手机数码',
          'https://example.com/images/iphone15-cover.jpg',
          '{"颜色": "原色钛金属", "存储容量": "256GB", "网络": "5G", "屏幕尺寸": "6.7英寸"}'::jsonb,
          150,
          4.8
      ),
      (
          '华为 Mate 60 Pro 512GB 雅川青',
          '华为旗舰手机，卫星通话功能，鸿蒙操作系统',
          6999.00,
          'active',
          '550e8400-e29b-41d4-a716-446655440001'::uuid,
          1,
          '手机数码',
          'https://example.com/images/mate60-cover.jpg',
          '{"颜色": "雅川青", "存储容量": "512GB", "网络": "5G", "卫星通话": "支持"}'::jsonb,
          200,
          4.7
      ),
      (
          '小米 14 Ultra 1TB 黑色',
          '小米影像旗舰，徕卡联合调校，专业摄影体验',
          6499.00,
          'pending_review',
          '550e8400-e29b-41d4-a716-446655440002'::uuid,
          1,
          '手机数码',
          'https://example.com/images/mi14-cover.jpg',
          '{"颜色": "黑色", "存储容量": "1TB", "摄像头": "徕卡四摄"}'::jsonb,
          0,
          0.0
      ),
      (
          'MacBook Pro 16英寸 M3芯片',
          '苹果专业级笔记本电脑，M3芯片，32GB内存',
          18999.00,
          'active',
          '550e8400-e29b-41d4-a716-446655440000'::uuid,
          2,
          '电脑办公',
          'https://example.com/images/macbook-cover.jpg',
          '{"芯片": "M3", "内存": "32GB", "硬盘": "1TB", "屏幕": "16英寸"}'::jsonb,
          80,
          4.9
      ),
      (
          '草稿商品测试',
          '这是一个草稿状态的商品',
          199.00,
          'draft',
          '550e8400-e29b-41d4-a716-446655440003'::uuid,
          3,
          '家居用品',
          'https://example.com/images/draft-cover.jpg',
          '{"测试": "草稿数据"}'::jsonb,
          0,
          0.0
      );

-- 插入商品图片数据
INSERT INTO product.images (product_id, url, type, sort_order, alt_text) VALUES
-- iPhone 15 Pro Max 图片
(1, 'https://example.com/images/iphone15-cover.jpg', 'cover', 1, 'iPhone 15 Pro Max 正面图'),
(1, 'https://example.com/images/iphone15-detail1.jpg', 'detail', 2, 'iPhone 15 Pro Max 背面图'),
(1, 'https://example.com/images/iphone15-detail2.jpg', 'detail', 3, 'iPhone 15 Pro Max 侧面图'),

-- 华为 Mate 60 Pro 图片
(2, 'https://example.com/images/mate60-cover.jpg', 'cover', 1, '华为 Mate 60 Pro 正面图'),
(2, 'https://example.com/images/mate60-detail1.jpg', 'detail', 2, '华为 Mate 60 Pro 背面图'),

-- 小米 14 Ultra 图片
(3, 'https://example.com/images/mi14-cover.jpg', 'cover', 1, '小米 14 Ultra 正面图'),
(3, 'https://example.com/images/mi14-detail1.jpg', 'detail', 2, '小米 14 Ultra 摄像头特写'),

-- MacBook Pro 图片
(4, 'https://example.com/images/macbook-cover.jpg', 'cover', 1, 'MacBook Pro 正面图'),
(4, 'https://example.com/images/macbook-detail1.jpg', 'detail', 2, 'MacBook Pro 键盘特写'),
(4, 'https://example.com/images/macbook-detail2.jpg', 'detail', 3, 'MacBook Pro 接口展示');

-- 函数：将 jsonb 键值对转换为 pgsync 期望的 key/value 数组结构
DROP FUNCTION product.jsonb_to_nested_attributes;
CREATE OR REPLACE FUNCTION product.jsonb_to_nested_attributes(jsonb_data jsonb)
    RETURNS jsonb AS $$
SELECT jsonb_agg(
               jsonb_build_object(
                       'key', key,
                       'value', value
               )
       )
FROM jsonb_each_text(jsonb_data) AS attr(key, value);
$$ LANGUAGE sql IMMUTABLE;

SELECT product.jsonb_to_nested_attributes('{"颜色": "红色", "内存": "16G"}');
-- -- 结果: [{"key": "颜色", "value": "红色"}, {"key": "内存", "value": "16G"}]
SHOW wal_level;
SHOW max_replication_slots;
SELECT * FROM pg_replication_slots;
