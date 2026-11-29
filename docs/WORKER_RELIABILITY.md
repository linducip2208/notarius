# WORKER RELIABILITY — STAGE 2

## Worker yang ada

| Worker | Trigger | Perubahan Stage 2 |
|---|---|---|
| Session cleanup + login_attempts cleanup | ticker 1 jam | context-aware, berhenti saat `Close()` |
| Reminder harian | ticker 24 jam | MySQL named lock + error log + context |
| Manual reminder | `POST /reminders/run` | memakai lock yang sama; 409 bila sibuk |
| Notification pool | `workers.Pool` | `Shutdown()` dipanggil saat app close |
| OCR | on-demand / queue | tidak diubah |

## Implementasi

`App` menyimpan `workerCtx`, `workerCancel`, `workerWG`. `Close()`:

1. cancel context;
2. tunggu goroutine selesai;
3. shutdown worker pool.

`main.go` memanggil `defer a.Close()` setelah server shutdown.

`runRemindersLocked(ctx)`:

- membuka `*sql.Conn` khusus;
- `GET_LOCK('notaryos_reminders', 0)`;
- bila 0 → `errJobBusy` (manual handler → HTTP 409);
- menjalankan scan;
- `RELEASE_LOCK` dan menutup koneksi.

Lock connection scoped dan dilepas eksplisit; tidak memakai Redis.

## Tes

`TestManualReminderRespectsCrossInstanceLock`:

1. login office_admin;
2. menahan `GET_LOCK` dari koneksi kedua (mensimulasikan instance lain);
3. `POST /reminders/run` → **409**;
4. release lock → POST → **303**.

## Residual

- Dua proses OS nyata belum dijalankan bersamaan; simulasi lock memakai koneksi
  MySQL terpisah.
- Reminder scan memproses seluruh kantor dalam satu lock global; bila jumlah
  kantor sangat besar, lock bisa lama. Untuk skala saat ini diterima.
- Worker tidak memakai leader election; lock per-job cukup.
