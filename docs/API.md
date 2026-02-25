# Laundry API Documentation

All API requests should be prefixed with `/api`.

## Authentication

### Login

- **Method**: `POST`
- **Path**: `/auth/login`
- **Body**:

  ```json
  {
    "email": "admin@example.com",
    "password": "password123"
  }
  ```

- **Success Response**: `200 OK`

  ```json
  {
    "status": "success",
    "message": "Success login",
    "data": "JWT_TOKEN_HERE"
  }
  ```

### Change Password

- **Method**: `POST`
- **Path**: `/auth/change-password`
- **Header**: `Authorization: Bearer <token>`
- **Body**:

  ```json
  {
    "old_password": "current_password",
    "new_password": "new_password123"
  }
  ```

## User Management (Admin Only)

### Get All Users

- **Method**: `GET`
- **Path**: `/users`
- **Header**: `Authorization: Bearer <token>`
- **Query Params**:
  - `page`: Page number (default: 1)
  - `limit`: Number of items (default: 10)
  - `search`: Search by name or email
  - `role`: Filter by role (admin/customer)
  - `status`: Filter by status (active/archived/all)
  - `sort_by`: Field to sort (default: created_at)
  - `order`: asc/desc (default: desc)
- **Success Response**: `200 OK`

### Create User

- **Method**: `POST`
- **Path**: `/users`
- **Header**: `Authorization: Bearer <token>`
- **Body**:

  ```json
  {
    "name": "Full Name",
    "email": "user@example.com",
    "password": "password123",
    "role": "customer"
  }
  ```

### Get User Detail

- **Method**: `GET`
- **Path**: `/users/:id`
- **Header**: `Authorization: Bearer <token>`

### Update User

- **Method**: `PUT`
- **Path**: `/users/:id`
- **Header**: `Authorization: Bearer <token>`
- **Body**:

  ```json
  {
    "name": "New Name",
    "email": "new@example.com",
    "role": "admin"
  }
  ```

### Archive User (Soft Delete)

- **Method**: `DELETE`
- **Path**: `/users/:id`
- **Header**: `Authorization: Bearer <token>`

### Restore User

- **Method**: `POST`
- **Path**: `/users/:id/restore`
- **Header**: `Authorization: Bearer <token>`

### Permanent Delete User

- **Method**: `DELETE`
- **Path**: `/users/:id/permanent`
- **Header**: `Authorization: Bearer <token>`
