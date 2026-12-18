//go:build integration

package repository_test

import (
	"context"
	"errors"
	"testing"

	"tiny-habit-club/api/migrations"
)

var errRollback = errors.New("rollback")

// The chat migration goes up, down and up again cleanly. It runs in a scratch
// schema with stub clubs and users tables, inside a transaction that is
// rolled back, so the shared database (and tests running against it) are
// never touched.
func TestChatMigrationUpDownUp(t *testing.T) {
	db := openMigratedDB(t)
	read := func(name string) string {
		b, err := migrations.FS.ReadFile("20261218070000_create_chat_messages." + name + ".sql")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	up, down := read("up"), read("down")
	err := db.InTx(context.Background(), func(ctx context.Context) error {
		c := db.Conn(ctx)
		exists := func(sql string) bool {
			var n int
			if err := c.Raw(sql).Scan(&n).Error; err != nil {
				t.Fatal(err)
			}
			return n > 0
		}
		hasTable := func() bool {
			return exists("SELECT count(*) FROM information_schema.tables WHERE table_schema = 'chat_mig' AND table_name = 'chat_messages'")
		}
		hasSeq := func() bool {
			return exists("SELECT count(*) FROM information_schema.columns WHERE table_schema = 'chat_mig' AND table_name = 'clubs' AND column_name = 'chat_seq'")
		}
		for _, sql := range []string{
			"CREATE SCHEMA chat_mig",
			"SET LOCAL search_path TO chat_mig",
			"CREATE TABLE clubs (id BIGSERIAL PRIMARY KEY)",
			"CREATE TABLE users (id BIGSERIAL PRIMARY KEY)",
		} {
			if err := c.Exec(sql).Error; err != nil {
				t.Fatal(err)
			}
		}
		for i, step := range []struct {
			sql  string
			want bool
		}{{up, true}, {down, false}, {up, true}} {
			if err := c.Exec(step.sql).Error; err != nil {
				t.Fatalf("step %d: %v", i, err)
			}
			if hasTable() != step.want || hasSeq() != step.want {
				t.Fatalf("step %d: table %v, chat_seq %v, want %v", i, hasTable(), hasSeq(), step.want)
			}
		}
		// The keys hold: one seq per club, one client id per club and user.
		for _, sql := range []string{
			"INSERT INTO clubs DEFAULT VALUES",
			"INSERT INTO users DEFAULT VALUES",
			"INSERT INTO chat_messages (club_id, seq, user_id, client_msg_id, body, created_at) VALUES (1, 1, 1, 'a', 'x', now())",
		} {
			if err := c.Exec(sql).Error; err != nil {
				t.Fatal(err)
			}
		}
		for _, dup := range []string{
			"INSERT INTO chat_messages (club_id, seq, user_id, client_msg_id, body, created_at) VALUES (1, 1, 1, 'b', 'x', now())",
			"INSERT INTO chat_messages (club_id, seq, user_id, client_msg_id, body, created_at) VALUES (1, 2, 1, 'a', 'x', now())",
			"INSERT INTO chat_messages (club_id, seq, user_id, client_msg_id, body, created_at) VALUES (1, 3, 1, 'c', '', now())",
		} {
			if err := c.Exec("SAVEPOINT s").Error; err != nil {
				t.Fatal(err)
			}
			if err := c.Exec(dup).Error; err == nil {
				t.Fatalf("accepted: %s", dup)
			}
			if err := c.Exec("ROLLBACK TO SAVEPOINT s").Error; err != nil {
				t.Fatal(err)
			}
		}
		return errRollback
	})
	if !errors.Is(err, errRollback) {
		t.Fatal(err)
	}
}
