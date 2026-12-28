package config

import "testing"

// Test cố ý sai để kiểm tra CI báo đỏ; nhánh này không merge.
func TestCIFail(t *testing.T) {
	t.Fatal("cố ý sai để thử CI")
}
