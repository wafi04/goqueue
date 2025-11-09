type Scheduler struct {
    Broker Broker
    Store  ScheduledTaskStore
}

// Check scheduled tasks setiap detik
func (s *Scheduler) Start() {
    ticker := time.NewTicker(1 * time.Second)
    for range ticker.C {
        tasks := s.Store.GetDueTasks(time.Now())
        for _, task := range tasks {
            s.Broker.Enqueue(task)  // Pindahkan ke queue
        }
    }
}
```

---

## 5. **STORAGE** (Penyimpanan)

**Fungsi:** Menyimpan metadata task, state, dan history untuk persistence dan recovery

**Apa yang disimpan:**
- Task metadata (ID, type, payload, status)
- Task results
- Task history & logs
- Worker status
- Queue statistics

**Kenapa perlu Storage:**
- **Reliability:** Kalau system crash, task tidak hilang
- **Monitoring:** Tracking task success/failure
- **Debugging:** Lihat history task yang error
- **Analytics:** Berapa task sukses/gagal per hari

---

## **FLOW LENGKAP: Bagaimana Semuanya Bekerja Bersama**
```
┌─────────────┐
│   CLIENT    │ (Your Application)
└──────┬──────┘
       │ 1. Enqueue Task
       ↓
┌─────────────────┐
│   API SERVER    │ (REST/gRPC Interface)
└────────┬────────┘
         │ 2. Send to Broker
         ↓
┌─────────────────┐      ┌──────────────┐
│     BROKER      │◄────►│   STORAGE    │ (Persistence)
│   (Redis/PG)    │      │  (PostgreSQL)│
└────────┬────────┘      └──────────────┘
         │ 3. Store in Queue
         │
    ┌────┴─────┐
    │          │
    ↓          ↓
┌─────────┐ ┌─────────┐
│ WORKER 1│ │ WORKER 2│ 4. Poll & Execute
└─────────┘ └─────────┘
    │          │
    └────┬─────┘
         │ 5. Acknowledge
         ↓
    ┌──────────┐
    │  RESULT  │
    └──────────┘

Parallel Process:
┌──────────────┐
│  SCHEDULER   │ → Check scheduled tasks
└──────────────┘    ↓
                Move to Broker when time comes
```

---

## **CONTOH REAL-WORLD USE CASE**

### Scenario: Sistem Email Marketing
```
1. USER ACTION:
   - Admin klik "Send Newsletter to 10,000 subscribers"

2. CLIENT enqueue task:
   client.Enqueue("send_newsletter", {
       newsletter_id: 123,
       subscribers: [list of 10k emails]
   })

3. BROKER:
   - Terima task
   - Split jadi 100 tasks (100 emails per task)
   - Simpan di queue "email"

4. SCHEDULER (optional):
   - Jika dijadwalkan, simpan dulu
   - Pindahkan ke queue saat waktunya tiba

5. WORKER (10 workers running):
   - Worker 1-10 ambil task dari queue
   - Setiap worker kirim 100 emails
   - Parallel processing = lebih cepat

6. STORAGE:
   - Simpan status setiap task
   - Track berapa email berhasil/gagal
   - Jika ada yang gagal → retry

7. RESULT:
   - 9,500 emails berhasil terkirim
   - 500 gagal → masuk DLQ untuk retry
   - Admin dapat report lengkap
```

---

## **KENAPA PERLU DISTRIBUTED TASK QUEUE?**

**Tanpa Task Queue:**
```
User Request → Server langsung process → User tunggu lama ❌
```

**Dengan Task Queue:**
```
User Request → Enqueue Task → Return immediately ✅
              ↓
         Worker process di background