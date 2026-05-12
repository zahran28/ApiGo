package logger

import (
    "context"
    "time"
    "go.mongodb.org/mongo-driver/mongo"
)

type ActivityLog struct {
    UserID    int64                  `bson:"user_id"`
    Action    string                 `bson:"action"`
    Metadata  map[string]interface{} `bson:"metadata"`
    CreatedAt time.Time              `bson:"created_at"`
}

func LogActivity(client *mongo.Client, dbName string, userID int64, action string, meta map[string]interface{}) {
    // Kita jalankan di background supaya tidak nungguin proses insert selesai
    go func() {
        collection := client.Database(dbName).Collection("activity_logs")
        
        logData := ActivityLog{
            UserID:    userID,
            Action:    action,
            Metadata:  meta,
            CreatedAt: time.Now(),
        }

        _, err := collection.InsertOne(context.Background(), logData)
        if err != nil {
            // Cukup log ke terminal kalau gagal, jangan gagalkan proses utama
            println("Gagal simpan log ke Mongo:", err.Error())
        }
    }()
}

type AdminAuditLog struct {
	AdminID   int64                  `bson:"admin_id"`
	Action    string                 `bson:"action"`
	IPAddress string                 `bson:"ip_address"`
	Metadata  map[string]interface{} `bson:"metadata,omitempty"`
	CreatedAt time.Time              `bson:"created_at"`
}

func LogAdminAction(client *mongo.Client, dbName string, adminID int64, action, ip string, meta map[string]interface{}) {
	if client == nil {
		return
	}
	go func() {
		collection := client.Database(dbName).Collection("admin_audit_logs")
		
		logData := AdminAuditLog{
			AdminID:   adminID,
			Action:    action,
			IPAddress: ip,
			Metadata:  meta,
			CreatedAt: time.Now(),
		}

		_, err := collection.InsertOne(context.Background(), logData)
		if err != nil {
			println("Gagal simpan admin audit log ke Mongo:", err.Error())
		}
	}()
}
