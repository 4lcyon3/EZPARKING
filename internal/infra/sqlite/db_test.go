package sqlite_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/4lcyon3/ezparking/internal/infra/sqlite"
)

const insertStay = `INSERT INTO stays(id,ticket_code,vehicle_type_id,placa_norm,entrada_utc,
tariff_version_id,cobertura_hasta_utc,tariff_snapshot_json) VALUES(?,?,?,?,?,?,?,'{}')`

const insertCobro = `INSERT INTO payments(stay_id,tipo,idempotency_key,hora_corte_utc,currency_code,
tarifa_minor,penalidades_minor,total_minor,method_id,desglose_json)
VALUES(?,'COBRO',?,'2026-11-23T15:03:00Z','PEN',?,?,?,1,'{}')`

const insertAnulacion = `INSERT INTO payments(stay_id,tipo,anula_payment_id,idempotency_key,
hora_corte_utc,currency_code,tarifa_minor,penalidades_minor,total_minor,desglose_json,motivo_anulacion,operador)
VALUES(1,'ANULACION',1,?,'2026-11-23T15:10:00Z','PEN',-700,0,-700,'{}',?,'admin')`

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("abrir base de prueba: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	seed := `
INSERT INTO vehicle_types(id,nombre,icono_key,requiere_placa) VALUES(1,'Automovil','car',1),(2,'Bicicleta','bike',0);
INSERT INTO tariff_schemes(id,nombre_libre,vehicle_type_id,unidad_contratacion) VALUES(1,'Estandar',1,'HORA');
INSERT INTO tariff_scheme_versions VALUES(1,1,1,'2026-11-23T08:00:00Z');
INSERT INTO tariff_tiers(id,version_id,orden,kind,limite_modo,limite_minutos,precio_minor) VALUES(1,1,1,'BLOQUE','DURACION',120,400);
INSERT INTO tariff_tiers(id,version_id,orden,kind,unidad_minutos,precio_minor) VALUES(2,1,2,'RECURRENTE',60,300);
INSERT INTO payment_methods(id,nombre) VALUES(1,'Efectivo');
INSERT INTO installation_profile(id,currency_code,minor_digits,pais,timezone,idioma,creado_utc)
  VALUES(1,'PEN',2,'PE','America/Lima','es','2026-11-23T08:00:00Z');
INSERT INTO stays(id,ticket_code,vehicle_type_id,placa_norm,entrada_utc,tariff_version_id,cobertura_hasta_utc,tariff_snapshot_json)
  VALUES(1,'T-0001',1,'ABC123','2026-11-23T13:00:00Z',1,'2026-11-23T15:00:00Z','{}');
INSERT INTO audit_log(hora_utc,tipo_op,entidad,entidad_id,descripcion)
  VALUES('2026-11-23T13:00:00Z','INGRESO','stays',1,'Ingreso ABC123');`
	if _, err := db.Exec(seed); err != nil {
		t.Fatalf("sembrar datos: %v", err)
	}
	return db
}

func TestPragmas(t *testing.T) {
	db := openTestDB(t)
	var fk int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&fk); err != nil || fk != 1 {
		t.Fatalf("foreign_keys=%d, se esperaba 1", fk)
	}
	var mode string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("journal_mode=%s, se esperaba wal", mode)
	}
}

func TestReglasDeIntegridad(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	mustFail := func(t *testing.T, q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err == nil {
			t.Fatal("se esperaba un rechazo de integridad y la operación fue aceptada")
		}
	}
	mustOK := func(t *testing.T, q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("operación legítima rechazada: %v", err)
		}
	}

	t.Run("foranea_inexistente", func(t *testing.T) {
		mustFail(t, insertStay, 9, "T-0009", 99, "ZZZ999", "2026-11-23T14:00:00Z", 1, "2026-11-23T16:00:00Z")
	})
	t.Run("placa_duplicada_activa", func(t *testing.T) {
		mustFail(t, insertStay, 2, "T-0002", 1, "ABC123", "2026-11-23T14:00:00Z", 1, "2026-11-23T16:00:00Z")
	})
	t.Run("bicicletas_sin_placa", func(t *testing.T) {
		mustOK(t, insertStay, 3, "T-0003", 2, nil, "2026-11-23T14:00:00Z", 1, "2026-11-23T16:00:00Z")
		mustOK(t, insertStay, 4, "T-0004", 2, nil, "2026-11-23T14:05:00Z", 1, "2026-11-23T16:05:00Z")
	})
	t.Run("ticket_duplicado", func(t *testing.T) {
		mustFail(t, insertStay, 5, "T-0001", 1, "NEW111", "2026-11-23T14:00:00Z", 1, "2026-11-23T16:00:00Z")
	})
	t.Run("cobro_legitimo", func(t *testing.T) { mustOK(t, insertCobro, 1, "k1", 700, 0, 700) })
	t.Run("cobro_duplicado", func(t *testing.T) { mustFail(t, insertCobro, 1, "k2", 700, 0, 700) })
	t.Run("idempotencia_repetida", func(t *testing.T) { mustFail(t, insertCobro, 3, "k1", 700, 0, 700) })
	t.Run("total_incoherente", func(t *testing.T) { mustFail(t, insertCobro, 3, "k9", 700, 0, 999) })

	t.Run("anulacion_con_motivo", func(t *testing.T) {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		for _, q := range []struct {
			sql  string
			args []any
		}{
			{insertAnulacion, []any{"r1", "Placa equivocada"}},
			{"UPDATE payments SET anulado=1 WHERE id=1", nil},
			{"UPDATE stays SET financiero='PENDIENTE', ocupacion='DENTRO' WHERE id=1", nil},
		} {
			if _, err := tx.ExecContext(ctx, q.sql, q.args...); err != nil {
				t.Fatalf("anulación legítima rechazada: %v", err)
			}
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("segunda_anulacion", func(t *testing.T) { mustFail(t, insertAnulacion, "r2", "Otro") })
	t.Run("anulacion_sin_motivo", func(t *testing.T) { mustFail(t, insertAnulacion, "r3", nil) })
	t.Run("recobro_tras_deshacer", func(t *testing.T) { mustOK(t, insertCobro, 1, "k3", 700, 0, 700) })
	t.Run("no_borrar_cobro", func(t *testing.T) { mustFail(t, "DELETE FROM payments WHERE id=1") })
	t.Run("no_borrar_egreso", func(t *testing.T) {
		mustOK(t, `INSERT INTO expenses(concepto,monto_minor,currency_code,hora_utc)
			VALUES('Luz',1000,'PEN','2026-11-23T16:00:00Z')`)
		mustFail(t, "DELETE FROM expenses")
	})
	t.Run("auditoria_inmutable_update", func(t *testing.T) {
		mustFail(t, "UPDATE audit_log SET descripcion='x' WHERE id=1")
	})
	t.Run("auditoria_inmutable_delete", func(t *testing.T) { mustFail(t, "DELETE FROM audit_log") })
	t.Run("divisa_bloqueada", func(t *testing.T) {
		mustFail(t, "UPDATE installation_profile SET currency_code='USD'")
	})

	t.Run("balance_neto", func(t *testing.T) {
		var neto int64
		if err := db.QueryRow("SELECT SUM(monto) FROM v_movimientos").Scan(&neto); err != nil {
			t.Fatal(err)
		}
		// +7.00 cobro, -7.00 anulación, +7.00 recobro, -10.00 egreso = -3.00
		if neto != -300 {
			t.Fatalf("balance=%d céntimos, se esperaba -300", neto)
		}
	})
}
