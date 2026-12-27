package main

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

func exampleScript(_ context.Context, _ *gorm.DB) error {
	fmt.Println("example script running")
	return nil
}
