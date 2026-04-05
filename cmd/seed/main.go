package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"

	"github.com/avito-internships/test-backend-1-ot4u/internal/auth"
	"github.com/avito-internships/test-backend-1-ot4u/internal/config"
	"github.com/avito-internships/test-backend-1-ot4u/internal/database"
)

const seedSQL = `
WITH namespace AS (
    SELECT '6ba7b810-9dad-11d1-80b4-00c04fd430c8'::uuid AS ns
),
seed_users AS (
    INSERT INTO users (id, email, role, password_hash)
    SELECT
        uuid_generate_v5((SELECT ns FROM namespace), 'seed-user-' || gs::text),
        format('seed-user-%s@example.com', gs),
        'user',
        NULL
    FROM generate_series(1, 9998) gs
    ON CONFLICT (id) DO NOTHING
    RETURNING id
),
seed_rooms AS (
    INSERT INTO rooms (id, name, description, capacity)
    SELECT
        uuid_generate_v5((SELECT ns FROM namespace), 'seed-room-' || gs::text),
        format('Seed Room %s', gs),
        format('Seeded meeting room %s for integration and load tests', gs),
        4 + (gs % 12)
    FROM generate_series(1, 50) gs
    RETURNING id
),
seed_schedules AS (
    INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
    SELECT
        uuid_generate_v5((SELECT ns FROM namespace), 'seed-schedule-' || row_number() OVER ()::text),
        r.id,
        ARRAY[1, 2, 3, 4, 5],
        TIME '09:00',
        TIME '19:00'
    FROM seed_rooms r
    RETURNING room_id
),
workdays AS (
    SELECT (CURRENT_DATE + offs) AS day
    FROM generate_series(0, 29) AS offs
    WHERE EXTRACT(ISODOW FROM CURRENT_DATE + offs) BETWEEN 1 AND 5
),
seed_slots AS (
    INSERT INTO slots (id, room_id, start_time, end_time)
    SELECT
        uuid_generate_v5(
            (SELECT ns FROM namespace),
            format('seed-slot-%s-%s-%s', r.id::text, w.day::text, slot_no)
        ),
        r.id,
        (w.day::timestamp + TIME '09:00' + (slot_no * INTERVAL '30 minutes')),
        (w.day::timestamp + TIME '09:00' + ((slot_no + 1) * INTERVAL '30 minutes'))
    FROM seed_rooms r
    CROSS JOIN workdays w
    CROSS JOIN generate_series(0, 19) AS slot_no
    RETURNING id
),
ordered_slots AS (
    SELECT id, row_number() OVER (ORDER BY id) AS rn
    FROM seed_slots
),
slot_meta AS (
    SELECT COALESCE(MAX(rn), 0) AS total_slots
    FROM ordered_slots
),
seed_active_bookings AS (
    INSERT INTO bookings (id, slot_id, user_id, status, conference_link)
    SELECT
        uuid_generate_v5((SELECT ns FROM namespace), 'seed-active-booking-' || os.rn::text),
        os.id,
        uuid_generate_v5((SELECT ns FROM namespace), 'seed-user-' || (((os.rn - 1) % 9998) + 1)::text),
        'active',
        CASE
            WHEN os.rn % 10 = 0 THEN format('https://conference.local/seed/%s', os.rn)
            ELSE NULL
        END
    FROM ordered_slots os
    WHERE os.rn % 4 = 0
    RETURNING id
)
INSERT INTO bookings (id, slot_id, user_id, status, conference_link)
SELECT
    uuid_generate_v5((SELECT ns FROM namespace), 'seed-cancelled-booking-' || gs::text),
    os.id,
    uuid_generate_v5((SELECT ns FROM namespace), 'seed-user-' || (((gs - 1) % 9998) + 1)::text),
    'cancelled',
    NULL
FROM generate_series(1, 97500) AS gs
JOIN slot_meta sm ON sm.total_slots > 0
JOIN ordered_slots os ON os.rn = ((gs - 1) % sm.total_slots) + 1;
`

func main() {
	ctx := context.Background()
	cfg, err := config.LoadSeed()
	if err != nil {
		exitf("config err: %v", err)
	}

	if err := database.Migrate(ctx, cfg.DatabaseURL); err != nil {
		exitf("migrate database: %v", err)
	}

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		exitf("connect database: %v", err)
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		exitf("begin transaction: %v", err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			exitf("rollback seed transaction: %v", rollbackErr)
		}
	}()

	if _, err := tx.Exec(ctx, `TRUNCATE TABLE bookings, slots, schedules, rooms RESTART IDENTITY CASCADE`); err != nil {
		exitf("cleanup old seed data: %v", err)
	}

	if _, err := tx.Exec(ctx, `
DELETE FROM users
WHERE id NOT IN ($1, $2)
`, auth.DummyAdminUserID, auth.DummyRegularUserID); err != nil {
		exitf("cleanup old seed data: %v", err)
	}

	if _, err := tx.Exec(ctx, seedSQL); err != nil {
		exitf("seed database: %v", err)
	}

	if err := tx.Commit(ctx); err != nil {
		exitf("commit seed transaction: %v", err)
	}

	fmt.Println("seed completed: 50 rooms, ~1000 slots/workday, 10000 users, 100000 bookings")
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
