# Go Auth Example

This project is a simple authentication server written in Go. It demonstrates basic user registration, login, session management, CSRF protection, and access to protected routes using Go's standard library and bcrypt for password hashing.

## Features

- **User Registration**: Register new users with a username and password.
- **Login**: Authenticate users and issue session and CSRF tokens.
- **Logout**: Invalidate session and CSRF tokens.
- **Protected Route**: Example endpoint that requires authentication and CSRF token.
- **Password Hashing**: Uses bcrypt for secure password storage.
- **Session & CSRF Tokens**: Secure random tokens for session and CSRF protection.

## Endpoints

| Endpoint     | Method | Description                  |
| ------------ | ------ | ---------------------------- |
| `/register`  | POST   | Register a new user          |
| `/login`     | POST   | Login and get tokens         |
| `/logout`    | POST   | Logout and invalidate tokens |
| `/protected` | POST   | Access protected content     |

## Usage

1. **Run the server:**

   ```sh
   go run main.go utils.go
   ```

   The server will start on `localhost:8080`.

2. **Register a user:**
   Send a POST request to `/register` with `username` and `password` form fields.

3. **Login:**
   Send a POST request to `/login` with `username` and `password`. On success, you will receive cookies for `session_token` and `csrf_token`.

4. **Access protected route:**
   Send a POST request to `/protected` with the `session_token` cookie and `X-CSRF-Token` header set to the CSRF token value.

5. **Logout:**
   Send a POST request to `/logout` with the `session_token` cookie and `username` form field.

## Example with `curl`

```
# Register
curl -X POST -d "username=test&password=pass" http://localhost:8080/register

# Login
curl -X POST -d "username=test&password=pass" -c cookies.txt http://localhost:8080/login

# Get CSRF token from cookies.txt
CSRF=$(grep csrf_token cookies.txt | awk '{print $7}')

# Access protected route
curl -X POST -b cookies.txt -H "X-CSRF-Token: $CSRF" http://localhost:8080/protected

# Logout
curl -X POST -b cookies.txt -d "username=test" http://localhost:8080/logout
```

## Notes

- This is a demonstration and not production-ready. Do not use as-is for real applications.
- No persistent storage: users are stored in memory and lost when the server restarts.
- No HTTPS: always use HTTPS in production.

## Dependencies

- [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt) for password hashing.

## License

MIT
