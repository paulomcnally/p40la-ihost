-- SPEC-167: foto de perfil de autos y casas.
-- El cliente sube únicamente la imagen recortada; el archivo original no se
-- persiste. La columna marca la versión para invalidar la caché de la URL.
ALTER TABLE autos ADD COLUMN photo_updated_at DATETIME;
ALTER TABLE homes ADD COLUMN photo_updated_at DATETIME;
