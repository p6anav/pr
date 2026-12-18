package ent

//go:generate go run -mod=mod entgo.io/ent/cmd/ent generate ./schema --target .
//go:generate go run -mod=mod github.com/swaggo/swag/cmd/swag init -g main.go -d ../../cmd/api,../handler,../dto,. -o ../../docs
