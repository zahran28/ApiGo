const res = await fetch(http://localhost:8081/api/v1/admin/products?limit=100, {
  headers: {
    // We need a valid token to test this, but we can just test if it returns 401 or panic
  }
});
console.log(res.status);
const text = await res.text();
console.log(text);
