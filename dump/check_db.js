const { Client } = require('pg');

const client = new Client({
  user: 'postgres',
  host: 'localhost',
  database: 'ecommerce_db',
  password: 'secret',
  port: 5432,
});

client.connect()
  .then(() => {
    return client.query('SELECT id, room_id, content FROM chat_messages ORDER BY created_at DESC LIMIT 5');
  })
  .then(res => {
    console.log("=== CHAT MESSAGES IN DB ===");
    if (res.rows.length === 0) {
      console.log("No messages found in DB.");
    } else {
      res.rows.forEach(row => {
        console.log(`[ID: ${row.id}] Room: ${row.room_id} | Content: ${row.content}`);
      });
    }
  })
  .catch(err => {
    console.error("DB Error:", err.message);
  })
  .finally(() => {
    client.end();
  });
