package handlers_test

import appjwt "go-fiber-starter/pkg/jwt"

func testJWTConfig() appjwt.Config {
	return appjwt.Config{
		SecretKey:       "test-secret-key-at-least-32-bytes-long",
		ExpiresDuration: 60,
	}
}
