package middleware

import "github.com/gofiber/fiber/v2"

// SecurityHeaders menambahkan security headers ke setiap response.
// Mirip dengan Helmet di Express.
func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Cegah MIME sniffing
		c.Set("X-Content-Type-Options", "nosniff")

		// Cegah clickjacking
		c.Set("X-Frame-Options", "DENY")

		// XSS protection (legacy, untuk browser lama)
		c.Set("X-XSS-Protection", "1; mode=block")

		// Referrer policy
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Permissions policy: disable feature yang tidak dipakai
		c.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		// HSTS hanya untuk HTTPS (di production)
		// Caller harus enable manual via reverse proxy / TLS termination
		// c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

		// Hapus header yang bocorin info server
		c.Set("Server", "")
		c.Set("X-Powered-By", "")

		return c.Next()
	}
}
