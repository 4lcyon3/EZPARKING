package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Seed siembra el catálogo inicial SOLO si la base está vacía de catálogo.
// Es idempotente: ejecutarla en cada arranque no duplica nada ni pisa los
// cambios del administrador. Los precios son plantillas editables, no reglas
// del sistema: el administrador los cambia desde Configuración.
func Seed(ctx context.Context, db *sql.DB) error {
	return NewTxManager(db).Within(ctx, func(c context.Context) error {
		ex := dbtx(c, db)
		now := formatTime(time.Now())

		var types int
		if err := ex.QueryRowContext(c, "SELECT COUNT(*) FROM vehicle_types").Scan(&types); err != nil {
			return err
		}
		if types == 0 {
			catalog := []struct {
				id            int64
				nombre, icono string
				placa         int
				precioHora    int64
			}{
				{1, "Automóvil", "car", 1, 500},
				{2, "Camioneta", "suv", 1, 700},
				{3, "Motocicleta", "motorcycle", 1, 300},
				{4, "Bicicleta", "bike", 0, 200},
				{5, "Camión", "truck", 1, 1000},
			}
			for _, t := range catalog {
				if _, err := ex.ExecContext(c,
					`INSERT INTO vehicle_types(id,nombre,icono_key,requiere_placa,activo,creado_utc)
					 VALUES(?,?,?,?,1,?)`, t.id, t.nombre, t.icono, t.placa, now); err != nil {
					return fmt.Errorf("sembrar tipo %s: %w", t.nombre, err)
				}
				if _, err := ex.ExecContext(c,
					`INSERT INTO tariff_schemes(id,nombre_libre,vehicle_type_id,unidad_contratacion,permite_cantidad,activo,creado_utc)
					 VALUES(?,'Por hora',?,'HORA',0,1,?)`, t.id, t.id, now); err != nil {
					return err
				}
				if _, err := ex.ExecContext(c,
					`INSERT INTO tariff_scheme_versions(id,scheme_id,version,publicado_utc) VALUES(?,?,1,?)`,
					t.id, t.id, now); err != nil {
					return err
				}
				if _, err := ex.ExecContext(c,
					`INSERT INTO tariff_tiers(version_id,orden,kind,unidad_minutos,precio_minor,politica_fraccion)
					 VALUES(?,1,'RECURRENTE',60,?,'INICIADA_COMPLETA')`, t.id, t.precioHora); err != nil {
					return err
				}
			}
		}

		var methods int
		if err := ex.QueryRowContext(c, "SELECT COUNT(*) FROM payment_methods").Scan(&methods); err != nil {
			return err
		}
		if methods == 0 {
			for _, m := range []struct {
				id     int64
				n, ico string
			}{{1, "Efectivo", "cash"}, {2, "Transferencia bancaria", "bank"}, {3, "Billetera digital", "wallet"}} {
				if _, err := ex.ExecContext(c,
					`INSERT INTO payment_methods(id,nombre,icono_key,activo) VALUES(?,?,?,1)`,
					m.id, m.n, m.ico); err != nil {
					return err
				}
			}
		}

		var profiles int
		if err := ex.QueryRowContext(c, "SELECT COUNT(*) FROM installation_profile").Scan(&profiles); err != nil {
			return err
		}
		if profiles == 0 {
			// Perfil PROVISIONAL. El onboarding (Fase 7) detecta país, divisa y
			// zona horaria del sistema y lo corrige. El trigger impide cambiar
			// la divisa en cuanto exista el primer movimiento financiero.
			if _, err := ex.ExecContext(c,
				`INSERT INTO installation_profile(id,currency_code,minor_digits,pais,timezone,idioma,onboarding_completado,creado_utc)
				 VALUES(1,'USD',2,'','UTC','es',0,?)`, now); err != nil {
				return err
			}
		}
		return nil
	})
}
