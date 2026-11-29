-- SPEC-166: registro de dispositivos por vivienda (etapa 1: inventario).
-- Catálogo abierto de tipos con semillas idempotentes, dispositivos con datos
-- técnicos flexibles y capabilities declaradas. Sin secretos ni llamadas de red.

CREATE TABLE IF NOT EXISTS home_device_types (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL DEFAULT '',
    icon TEXT NOT NULL DEFAULT 'other',
    is_system INTEGER NOT NULL DEFAULT 0,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT OR IGNORE INTO home_device_types (slug, name, icon, is_system, sort_order) VALUES
    ('light', 'Luz', 'bolt', 1, 10),
    ('switch', 'Apagador', 'bolt', 1, 20),
    ('plug', 'Enchufe', 'bolt', 1, 30),
    ('tv', 'Televisor', 'tv', 1, 40),
    ('speaker', 'Parlante', 'radio', 1, 50),
    ('coffee_maker', 'Cafetera', 'coffee', 1, 60),
    ('refrigerator', 'Refrigerador', 'other', 1, 70),
    ('microwave', 'Microondas', 'flame', 1, 80),
    ('washing_machine', 'Lavadora', 'laundry', 1, 90),
    ('air_conditioner', 'Aire acondicionado', 'signal', 1, 100),
    ('curtain', 'Cortina', 'window', 1, 110),
    ('camera', 'Cámara', 'camera', 1, 120),
    ('sensor', 'Sensor', 'alarm', 1, 130),
    ('lock', 'Cerradura', 'lock', 1, 140),
    ('network', 'Red', 'wifi', 1, 150),
    ('other', 'Otro', 'other', 1, 160);

CREATE TABLE IF NOT EXISTS home_devices (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    home_id INTEGER NOT NULL,
    type_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    name_normalized TEXT NOT NULL,
    brand TEXT NOT NULL DEFAULT '',
    model TEXT NOT NULL DEFAULT '',
    year INTEGER,
    serial_number TEXT NOT NULL DEFAULT '',
    location TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    protocol TEXT NOT NULL DEFAULT 'manual'
        CHECK (protocol IN ('manual','ewelink-ihost','sony-bravia','sonoff-diy','matter','other')),
    host TEXT NOT NULL DEFAULT '',
    mac TEXT NOT NULL DEFAULT '',
    integration_ref TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'active'
        CHECK (status IN ('active','archived')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (home_id) REFERENCES homes(id) ON DELETE CASCADE,
    FOREIGN KEY (type_id) REFERENCES home_device_types(id)
);

CREATE INDEX IF NOT EXISTS idx_home_devices_home_status
    ON home_devices(home_id, status, name);
CREATE INDEX IF NOT EXISTS idx_home_devices_type
    ON home_devices(home_id, type_id);
CREATE UNIQUE INDEX IF NOT EXISTS ux_home_devices_name
    ON home_devices(home_id, name_normalized)
    WHERE status = 'active';
CREATE UNIQUE INDEX IF NOT EXISTS ux_home_devices_serial
    ON home_devices(home_id, serial_number)
    WHERE serial_number <> '' AND status = 'active';
CREATE UNIQUE INDEX IF NOT EXISTS ux_home_devices_mac
    ON home_devices(home_id, mac)
    WHERE mac <> '' AND status = 'active';

CREATE TABLE IF NOT EXISTS home_device_attributes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    device_id INTEGER NOT NULL,
    label TEXT NOT NULL,
    value TEXT NOT NULL DEFAULT '',
    unit TEXT NOT NULL DEFAULT '',
    sort_order INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (device_id) REFERENCES home_devices(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_home_device_attributes_owner
    ON home_device_attributes(device_id, sort_order, id);

CREATE TABLE IF NOT EXISTS home_device_capabilities (
    device_id INTEGER NOT NULL,
    capability TEXT NOT NULL,
    source TEXT NOT NULL DEFAULT 'template'
        CHECK (source IN ('template','manual','observed')),
    PRIMARY KEY (device_id, capability),
    FOREIGN KEY (device_id) REFERENCES home_devices(id) ON DELETE CASCADE
);
