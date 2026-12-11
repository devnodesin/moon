### Filtering

Filter results using `?{field}[op]=value`. Supported operators: `eq`, `ne`, `gt`, `lt`, `gte`, `lte`, `like`, `in`.

```bash
curl -s -X GET "http://localhost:6000/data/products:query?quantity[gt]=5&brand[eq]=Wow" \
    -H "Authorization: Bearer $ACCESS_TOKEN" | jq .
```

**Response (200 OK):**

```json
{
  "message": "Resources retrieved successfully",
  "data": [
    {
      "brand": "Wow",
      "details": "Ergonomic wireless mouse",
      "id": "01M9JCC1BMHJFWFVZPY0ZV9ZYA",
      "price": 29,
      "quantity": 10,
      "title": "Wireless Mouse"
    },
    {
      "brand": "Wow",
      "details": "Full HD monitor",
      "id": "01M9JCC1BRNGNMQ2CBKS9C4Q8X",
      "price": 199,
      "quantity": 20,
      "title": "Monitor 21 inch"
    },
    {
      "brand": "Wow",
      "details": "Adjustable laptop stand",
      "id": "01M9JCC1BSKVKABDA8Y5V78Y9Y",
      "price": 49,
      "quantity": 8,
      "title": "Laptop Stand"
    }
  ],
  "meta": {
    "count": 3,
    "current_page": 1,
    "per_page": 15,
    "total": 3,
    "total_pages": 1
  },
  "links": {
    "first": "/data/products:query?brand%5Beq%5D=Wow&page=1&per_page=15&quantity%5Bgt%5D=5",
    "last": "/data/products:query?brand%5Beq%5D=Wow&page=1&per_page=15&quantity%5Bgt%5D=5",
    "next": null,
    "prev": null
  }
}
```

### Sorting

Use `?sort={field1,-field2}` to sort. Prefix with `-` for descending. Multiple fields are comma-separated.

```bash
curl -s -X GET "http://localhost:6000/data/products:query?sort=-quantity,title" \
    -H "Authorization: Bearer $ACCESS_TOKEN" | jq .
```

**Response (200 OK):**

```json
{
  "message": "Resources retrieved successfully",
  "data": [
    {
      "brand": "Orange",
      "details": "Gaming keyboard",
      "id": "01M9JCC1BPCETJCJGCM2J4V4MG",
      "price": 19,
      "quantity": 55,
      "title": "USB Keyboard"
    },
    {
      "brand": "Wow",
      "details": "Full HD monitor",
      "id": "01M9JCC1BRNGNMQ2CBKS9C4Q8X",
      "price": 199,
      "quantity": 20,
      "title": "Monitor 21 inch"
    },
    {
      "brand": "Wow",
      "details": "Ergonomic wireless mouse",
      "id": "01M9JCC1BMHJFWFVZPY0ZV9ZYA",
      "price": 29,
      "quantity": 10,
      "title": "Wireless Mouse"
    },
    {
      "brand": "Wow",
      "details": "Adjustable laptop stand",
      "id": "01M9JCC1BSKVKABDA8Y5V78Y9Y",
      "price": 49,
      "quantity": 8,
      "title": "Laptop Stand"
    },
    {
      "brand": "Orange",
      "details": "1080p webcam",
      "id": "01M9JCC1BVB77HRAHYQ70RP1BS",
      "price": 79,
      "quantity": 3,
      "title": "Webcam HD"
    }
  ],
  "meta": {
    "count": 5,
    "current_page": 1,
    "per_page": 15,
    "total": 5,
    "total_pages": 1
  },
  "links": {
    "first": "/data/products:query?page=1&per_page=15&sort=-quantity%2Ctitle",
    "last": "/data/products:query?page=1&per_page=15&sort=-quantity%2Ctitle",
    "next": null,
    "prev": null
  }
}
```

### Full-Text Search

Use `?q={term}` to search across all string fields. Matching is case-insensitive (substring match).

```bash
curl -s -X GET "http://localhost:6000/data/products:query?q=mouse" \
    -H "Authorization: Bearer $ACCESS_TOKEN" | jq .
```

**Response (200 OK):**

```json
{
  "message": "Resources retrieved successfully",
  "data": [
    {
      "brand": "Wow",
      "details": "Ergonomic wireless mouse",
      "id": "01M9JCC1BMHJFWFVZPY0ZV9ZYA",
      "price": 29,
      "quantity": 10,
      "title": "Wireless Mouse"
    }
  ],
  "meta": {
    "count": 1,
    "current_page": 1,
    "per_page": 15,
    "total": 1,
    "total_pages": 1
  },
  "links": {
    "first": "/data/products:query?page=1&per_page=15&q=mouse",
    "last": "/data/products:query?page=1&per_page=15&q=mouse",
    "next": null,
    "prev": null
  }
}
```

### Field Selection

Use `?fields={field1,field2}` to return only the specified columns (`id` is always included).

```bash
curl -s -X GET "http://localhost:6000/data/products:query?fields=quantity,title" \
    -H "Authorization: Bearer $ACCESS_TOKEN" | jq .
```

**Response (200 OK):**

```json
{
  "message": "Resources retrieved successfully",
  "data": [
    {
      "id": "01M9JCC1BMHJFWFVZPY0ZV9ZYA",
      "quantity": 10,
      "title": "Wireless Mouse"
    },
    {
      "id": "01M9JCC1BPCETJCJGCM2J4V4MG",
      "quantity": 55,
      "title": "USB Keyboard"
    },
    {
      "id": "01M9JCC1BRNGNMQ2CBKS9C4Q8X",
      "quantity": 20,
      "title": "Monitor 21 inch"
    },
    {
      "id": "01M9JCC1BSKVKABDA8Y5V78Y9Y",
      "quantity": 8,
      "title": "Laptop Stand"
    },
    {
      "id": "01M9JCC1BVB77HRAHYQ70RP1BS",
      "quantity": 3,
      "title": "Webcam HD"
    }
  ],
  "meta": {
    "count": 5,
    "current_page": 1,
    "per_page": 15,
    "total": 5,
    "total_pages": 1
  },
  "links": {
    "first": "/data/products:query?fields=quantity%2Ctitle&page=1&per_page=15",
    "last": "/data/products:query?fields=quantity%2Ctitle&page=1&per_page=15",
    "next": null,
    "prev": null
  }
}
```

### Pagination

Use `?per_page={n}&page={p}` to paginate. Default `per_page` is 15; maximum is 200.

```bash
curl -s -X GET "http://localhost:6000/data/products:query?per_page=2&page=1" \
    -H "Authorization: Bearer $ACCESS_TOKEN" | jq .
```

**Response (200 OK):**

```json
{
  "message": "Resources retrieved successfully",
  "data": [
    {
      "brand": "Wow",
      "details": "Ergonomic wireless mouse",
      "id": "01M9JCC1BMHJFWFVZPY0ZV9ZYA",
      "price": 29,
      "quantity": 10,
      "title": "Wireless Mouse"
    },
    {
      "brand": "Orange",
      "details": "Gaming keyboard",
      "id": "01M9JCC1BPCETJCJGCM2J4V4MG",
      "price": 19,
      "quantity": 55,
      "title": "USB Keyboard"
    }
  ],
  "meta": {
    "count": 2,
    "current_page": 1,
    "per_page": 2,
    "total": 5,
    "total_pages": 3
  },
  "links": {
    "first": "/data/products:query?page=1&per_page=2",
    "last": "/data/products:query?page=3&per_page=2",
    "next": "/data/products:query?page=2&per_page=2",
    "prev": null
  }
}
```

### Combined Query Options

Combine filtering, sorting, field selection, and pagination in one request.

```bash
curl -s -X GET "http://localhost:6000/data/products:query?brand[eq]=Wow&sort=-price&fields=title,price,quantity&per_page=10&page=1" \
    -H "Authorization: Bearer $ACCESS_TOKEN" | jq .
```

**Response (200 OK):**

```json
{
  "message": "Resources retrieved successfully",
  "data": [
    {
      "id": "01M9JCC1BRNGNMQ2CBKS9C4Q8X",
      "price": 199,
      "quantity": 20,
      "title": "Monitor 21 inch"
    },
    {
      "id": "01M9JCC1BSKVKABDA8Y5V78Y9Y",
      "price": 49,
      "quantity": 8,
      "title": "Laptop Stand"
    },
    {
      "id": "01M9JCC1BMHJFWFVZPY0ZV9ZYA",
      "price": 29,
      "quantity": 10,
      "title": "Wireless Mouse"
    }
  ],
  "meta": {
    "count": 3,
    "current_page": 1,
    "per_page": 10,
    "total": 3,
    "total_pages": 1
  },
  "links": {
    "first": "/data/products:query?brand%5Beq%5D=Wow&fields=title%2Cprice%2Cquantity&page=1&per_page=10&sort=-price",
    "last": "/data/products:query?brand%5Beq%5D=Wow&fields=title%2Cprice%2Cquantity&page=1&per_page=10&sort=-price",
    "next": null,
    "prev": null
  }
}
```
