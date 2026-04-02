// Package fileutil 提供文件相关的工具函数
package fileutil

import (
	"sync"
)

// BufferPool 复用字节切片的通用池，全局共享以减少GC压力
var BufferPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, 1024*1024) // 默认 1MB
	},
}

// GetBuffer 从pool获取至少指定大小的缓冲区
func GetBuffer(size int) []byte {
	buf := BufferPool.Get().([]byte)
	if len(buf) < size {
		return make([]byte, size)
	}
	return buf[:size]
}

// PutBuffer 归还缓冲区到pool
func PutBuffer(buf []byte) {
	BufferPool.Put(buf)
}
