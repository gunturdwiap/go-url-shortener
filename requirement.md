# URL Shortening Service — Requirements & API Specification

## Requirements
You should create a **RESTful API** for a URL shortening service. The API should allow users to:

- Create a new short URL  
- Retrieve an original URL from a short URL  
- Update an existing short URL  
- Delete an existing short URL  
- Get statistics on the short URL (e.g., number of times accessed)

Optionally, you may set up:
- A minimal frontend to interact with the API  
- Redirects for short URLs to the original URLs  

---

## API Endpoints

### **Create Short URL**
Create a new short URL using **POST**:

```

POST /shorten
{
"url": "[https://www.example.com/some/long/url](https://www.example.com/some/long/url)"
}

````

**Response — 201 Created**
```json
{
  "id": "1",
  "url": "https://www.example.com/some/long/url",
  "shortCode": "abc123",
  "createdAt": "2021-09-01T12:00:00Z",
  "updatedAt": "2021-09-01T12:00:00Z"
}
````

**On Validation Error — 400 Bad Request**

Short codes must be **unique** and **randomly generated**.

---

### **Retrieve Original URL**

Retrieve the original URL using **GET**:

```
GET /shorten/abc123
```

**Response — 200 OK**

```json
{
  "id": "1",
  "url": "https://www.example.com/some/long/url",
  "shortCode": "abc123",
  "createdAt": "2021-09-01T12:00:00Z",
  "updatedAt": "2021-09-01T12:00:00Z"
}
```

**On Not Found — 404 Not Found**

> Your frontend should handle redirecting users to the original URL.

---

### **Update Short URL**

Update an existing short URL using **PUT**:

```
PUT /shorten/abc123
{
  "url": "https://www.example.com/some/updated/url"
}
```

**Response — 200 OK**

```json
{
  "id": "1",
  "url": "https://www.example.com/some/updated/url",
  "shortCode": "abc123",
  "createdAt": "2021-09-01T12:00:00Z",
  "updatedAt": "2021-09-01T12:30:00Z"
}
```

**On Validation Error — 400 Bad Request**
**On Not Found — 404 Not Found**

---

### **Delete Short URL**

Delete an existing short URL using **DELETE**:

```
DELETE /shorten/abc123
```

**Response — 204 No Content**
**On Not Found — 404 Not Found**

---

### **Get URL Statistics**

Retrieve access statistics using **GET**:

```
GET /shorten/abc123/stats
```

**Response — 200 OK**

```json
{
  "id": "1",
  "url": "https://www.example.com/some/long/url",
  "shortCode": "abc123",
  "createdAt": "2021-09-01T12:00:00Z",
  "updatedAt": "2021-09-01T12:00:00Z",
  "accessCount": 10
}
```

**On Not Found — 404 Not Found**

---

## Tech Stack

You may use **any language, framework, and database**. Suggested options:

### **Languages & Frameworks**

* JavaScript → Node.js + Express
* Python → Flask or Django
* Java → Spring Boot
* Ruby → Ruby on Rails

### **Databases**

* SQL → MySQL
* NoSQL → MongoDB

---

## Project Goal

Implement the **core functionality** of the API:

* Create
* Retrieve
* Update
* Delete
* Track & retrieve access statistics

Authentication/authorization is **not required**.

---
