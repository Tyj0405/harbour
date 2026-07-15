package auth

type Interceptor struct {
}

func RequireAuth() *Interceptor {
	var interceptor Interceptor
	return &interceptor
}
