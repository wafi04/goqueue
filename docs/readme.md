```

---

## **2. BROKER (Message Broker)**

**Tugas:** Perantara antara Client dan Worker

**Seperti:**
- Kantor pos (terima surat, simpan, kasih ke kurir)
- WhatsApp server (terima pesan, simpan, kirim ke penerima)

**Yang dilakukan Broker:**
```
1. Terima task dari client
2. Simpan task ke Redis/Database
3. Masukkan task ke queue (antrian)
4. Kasih task ke worker yang available
5. Tracking status task (pending, processing, completed)
```

**File Code:**
- `broker.go` → Interface (kontrak)
- `redis.go` → Implementasi pakai Redis
- `errors.go` → Error handling

---

## **3. QUEUE (Antrian)**

**Tugas:** Tempat task menunggu sebelum diproses

**Jenis Queue:**
```
high_priority   → [Task A] [Task B] → Urgent tasks
default         → [Task C] [Task D] → Normal tasks
low_priority    → [Task E] [Task F] → Background tasks
dlq (Dead Letter Queue) → [Failed tasks]
```

**Karakteristik:**
- FIFO (First In First Out) atau berdasarkan priority
- Persistent (tidak hilang walau server restart)
- Bisa ada banyak queue

---

## **4. WORKER (Task Executor)**

**Tugas:** Ambil task dari queue dan eksekusi

**Seperti:**
- Karyawan yang ambil pekerjaan dari inbox
- Chef yang ambil pesanan dari counter

**Yang dilakukan Worker:**
```
1. Connect ke Broker
2. Loop terus-menerus:
   a. Ambil task dari queue
   b. Eksekusi task (resize image, kirim email, dll)
   c. Kalau sukses → Acknowledge
   d. Kalau gagal → Retry atau masuk DLQ
3. Bisa banyak worker bekerja parallel (scaling)
```

**File Code:**
- `worker.go` → Worker pool management
- `handler.go` → Function yang eksekusi task

---

## **5. SCHEDULER (Penjadwal)**

**Tugas:** Jalankan task di waktu tertentu

**Contoh:**
```
- Kirim email reminder 1 jam lagi
- Backup database setiap hari jam 2 pagi
- Generate report setiap Senin
- Birthday email di hari ulang tahun user
```

**Yang dilakukan Scheduler:**
```
1. Simpan task dengan timestamp
2. Check setiap detik: "Apakah ada task yang sudah waktunya?"
3. Kalau sudah waktunya → Pindahkan ke queue
4. Worker ambil dan eksekusi
```

**File Code:**
- `scheduler.go` → Scheduled task management

---

## **6. STORAGE (Database/Redis)**

**Tugas:** Simpan data untuk persistence

**Yang disimpan:**
```
- Task metadata (ID, type, payload, status)
- Task history (kapan dibuat, diproses, selesai)
- Queue statistics (berapa pending, processing, completed)
- Worker status (online/offline)
```

**Kenapa perlu Storage:**
- Kalau server crash, task tidak hilang
- Bisa tracking history task
- Monitoring & analytics

---

# 🔄 **ALUR LENGKAP: Dari Awal Sampai Akhir**

## **Scenario: User Upload Foto**
```
┌─────────────────────────────────────────────────────────────┐
│                    FULL FLOW                                 │
└─────────────────────────────────────────────────────────────┘

1️⃣ USER ACTION
   User klik "Upload Photo" di website
   
2️⃣ CLIENT (Web Server)
   POST /api/photos/upload
   ↓
   Save photo to disk
   ↓
   Enqueue task: {
       type: "resize_image",
       payload: {
           photo_id: 12345,
           sizes: [800x600, 400x300, 100x100]
       }
   }
   ↓
   Return response: "Photo uploaded! Processing..."
   (User tidak tunggu, langsung dapat response)

3️⃣ BROKER (Redis)
   Terima task dari client
   ↓
   Generate task ID: "task-abc-123"
   ↓
   Simpan task data ke Redis:
   - Key: "task:task-abc-123"
   - Value: {id, type, payload, state: "pending"}
   ↓
   Add task ke queue:
   - Queue: "queue:default"
   - Priority: 5
   ↓
   Update statistics:
   - stats:default → pending: +1

4️⃣ WORKER (Background Process)
   Worker sedang running dan polling queue
   ↓
   Dequeue task dari "queue:default"
   ↓
   Dapat task: "resize_image"
   ↓
   Update state: "processing"
   ↓
   Execute handler:
   - Load image from disk
   - Resize to 800x600 → Save
   - Resize to 400x300 → Save
   - Resize to 100x100 → Save
   ↓
   Kalau SUCCESS:
     - Acknowledge task
     - Update state: "completed"
     - Update stats: completed: +1
   ↓
   Kalau FAILED:
     - Reject task
     - Retry 3x dengan exponential backoff
     - Kalau masih gagal → Dead Letter Queue

5️⃣ RESULT
   User refresh page → Lihat thumbnail sudah ready ✅
```

---

# 📊 **DIAGRAM ALUR VISUAL**
```
┌──────────┐
│  CLIENT  │ (Your Web/Mobile App)
│ (Golang) │
└────┬─────┘
     │ 1. Enqueue Task
     ↓
┌─────────────────┐
│   API SERVER    │ (REST/gRPC)
│   (Optional)    │
└────────┬────────┘
         │ 2. Send to Broker
         ↓
┌─────────────────────────────────────┐
│          BROKER (Redis)             │
│ ┌─────────────────────────────────┐ │
│ │  Queue: default                 │ │
│ │  [Task1][Task2][Task3][Task4]   │ │
│ └─────────────────────────────────┘ │
│                                     │
│ ┌─────────────────────────────────┐ │
│ │  Queue: high_priority           │ │
│ │  [Urgent1][Urgent2]             │ │
│ └─────────────────────────────────┘ │
│                                     │
│ ┌─────────────────────────────────┐ │
│ │  Scheduled Tasks                │ │
│ │  Task5 → Execute at 14:00       │ │
│ └─────────────────────────────────┘ │
└──────────────┬──────────────────────┘
               │ 3. Workers Poll
         ┌─────┴──────┐
         │            │
         ↓            ↓
    ┌─────────┐  ┌─────────┐
    │WORKER 1 │  │WORKER 2 │  (Can scale to 100s)
    │ 🔄 Busy │  │ 💤 Idle │
    └─────────┘  └─────────┘
         │            │
         │ 4. Execute Task
         ↓            ↓
    ┌─────────────────────┐
    │   TASK HANDLERS     │
    │ - ResizeImage()     │
    │ - SendEmail()       │
    │ - GenerateReport()  │
    └─────────────────────┘
         │
         │ 5. Result
         ↓
    ┌─────────────────────┐
    │    STORAGE          │
    │  (Task History)     │
    └─────────────────────┘