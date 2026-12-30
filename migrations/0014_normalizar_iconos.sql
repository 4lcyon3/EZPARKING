-- +goose Up
-- El catálogo inicial sembró "bike" para la bicicleta, pero el sistema de
-- iconos la llama "bicycle". Sin la clave canónica, el glifo caía al de reserva
-- —que parece un bus— y el selector de Configuración no la reconocía.
UPDATE vehicle_types SET icono_key = 'bicycle' WHERE lower(icono_key) = 'bike';
UPDATE vehicle_types SET icono_key = 'motorcycle' WHERE lower(icono_key) = 'moto';
UPDATE vehicle_types SET icono_key = 'car' WHERE lower(icono_key) = 'auto';
UPDATE vehicle_types SET icono_key = 'truck' WHERE lower(icono_key) IN ('camion','camión');

UPDATE payment_methods SET icono_key = 'cash' WHERE lower(icono_key) = 'efectivo';
UPDATE payment_methods SET icono_key = 'transfer' WHERE lower(icono_key) = 'transferencia';
UPDATE payment_methods SET icono_key = 'wallet' WHERE lower(icono_key) = 'billetera';

-- +goose Down
-- No se revierte: "bicycle" es la clave correcta y la tabla de equivalencias
-- de la interfaz sigue entendiendo "bike" si apareciera en un dato antiguo.
SELECT 1;