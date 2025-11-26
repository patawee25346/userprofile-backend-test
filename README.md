# API Profile Backend - Quick Start

## 1️⃣ Requirements
- **Docker & Docker Compose** (จำเป็น)
- Postman (สำหรับทดสอบ API)

**หมายเหตุ**: 
- ไม่ต้องติดตั้ง Go, MySQL, หรือ phpMyAdmin แยกต่างหาก
- Docker จะ pull images และ build ทุกอย่างให้อัตโนมัติเมื่อรันคำสั่ง `docker-compose up -d --build`
- Go 1.23.0+ ใช้เฉพาะตอน development (ถ้าต้องการรันโค้ดโดยตรง)

---

## 2️⃣ รันโปรเจค

### รัน Docker Compose

```bash
docker-compose up -d --build
```

**คำอธิบาย**:
- `--build` จะ build API image จาก Dockerfile อัตโนมัติ
- MySQL และ phpMyAdmin images จะถูก pull จาก Docker Hub อัตโนมัติ
- **ไม่ต้องติดตั้งหรือเตรียมอะไรเพิ่มเติม** - รันคำสั่งเดียวแล้วใช้ได้เลย

**ครั้งแรกที่รัน**: อาจใช้เวลาสักครู่ในการ pull images และ build (ประมาณ 2-5 นาที)

### Services ที่จะรัน

| Service | Port | URL/Usage |
|---------|------|-----------|
| API Backend | 8080 | http://localhost:8080 |
| MySQL DB | 3306 | internal connection |
| phpMyAdmin | 8081 | http://localhost:8081 |

### DB Config

Database จะถูกสร้างอัตโนมัติเมื่อรัน Docker Compose:

- **Host**: `db` (ภายใน Docker network) หรือ `localhost` (จากเครื่อง host)
- **Port**: `3306`
- **Database**: `profiledb`
- **Username**: `apiprofileuser`
- **Password**: `apiprofilepass`
- **Root Password**: `rootpass`

**หมายเหตุ**: Database migration จะทำงานอัตโนมัติเมื่อ API เริ่มต้น

### คำสั่งเพิ่มเติม

```bash
# ดู logs
docker-compose logs -f api

# หยุด services
docker-compose down

# หยุดและลบ volumes (ลบข้อมูลใน database)
docker-compose down -v

# Restart services
docker-compose restart
```

---

## 3️⃣ API Endpoints

### POST /api/users
สร้างผู้ใช้ใหม่

**URL**: `http://localhost:8080/api/users`  
**Method**: `POST`  
**Content-Type**: `application/json`

**Request Body**:
```json
{
  "firstname": "John",
  "lastname": "Doe",
  "email": "john.doe@example.com",
  "phone": "0812345678",
  "sex": "Male",
  "birth_date": "1990-01-15",
  "occupation": "Software Engineer",
  "profile": "Experienced developer"
}
```

**Response (201 Created)**:
```json
{
  "status": "success",
  "data": {
    "id": 1,
    "firstname": "John",
    "lastname": "Doe",
    "email": "john.doe@example.com",
    "phone": "0812345678",
    "sex": "Male",
    "birth_date": "1990-01-15",
    "occupation": "Software Engineer",
    "profile": "Experienced developer",
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T10:00:00Z"
  }
}
```

### GET /api/users
ดึงรายการผู้ใช้ทั้งหมด

**URL**: `http://localhost:8080/api/users`  
**Method**: `GET`

**Response (200 OK)**:
```json
{
  "status": "success",
  "data": [
    {
      "id": 1,
      "firstname": "John",
      "lastname": "Doe",
      "email": "john.doe@example.com",
      "phone": "0812345678",
      "sex": "Male",
      "birth_date": "1990-01-15",
      "occupation": "Software Engineer",
      "profile": "Experienced developer",
      "created_at": "2024-01-01T10:00:00Z",
      "updated_at": "2024-01-01T10:00:00Z"
    }
  ]
}
```

---

## 4️⃣ ทดสอบด้วย Postman

### ตัวอย่างการทดสอบ POST /api/users

1. เปิด Postman
2. สร้าง Request ใหม่
3. ตั้งค่า:
   - **Method**: `POST`
   - **URL**: `http://localhost:8080/api/users`
   - **Headers**: 
     - `Content-Type: application/json`
   - **Body** (raw JSON):
     ```json
     {
       "firstname": "John",
       "lastname": "Doe",
       "email": "john.doe@example.com",
       "phone": "0812345678",
       "sex": "Male",
       "birth_date": "1990-01-15",
       "occupation": "Software Engineer",
       "profile": "Experienced developer"
     }
     ```
4. กด Send

### ตัวอย่างการทดสอบ GET /api/users

1. สร้าง Request ใหม่
2. ตั้งค่า:
   - **Method**: `GET`
   - **URL**: `http://localhost:8080/api/users`
3. กด Send

---

## 5️⃣ เข้าถึง phpMyAdmin

- **URL**: http://localhost:8081
- **Username**: `root`
- **Password**: `rootpass`
