package main

// Пишите тесты в этом файле

import (
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var randRange = rand.New(rand.NewSource(time.Now().UnixNano()))

func testData(n int) []int {
	if n <= 0 {
		return []int{}
	}
	data := make([]int, n)
	for i := 0; i < n; i++ {
		data[i] = randRange.Intn(1_000_000_000) + 1
	}
	return data
}

func TestGenerateRandomElements(t *testing.T) {
	assert.Empty(t, generateRandomElements(0))
	assert.Empty(t, generateRandomElements(-5))

	a := generateRandomElements(1)
	require.Len(t, a, 1)
	assert.Greater(t, a[0], 0)

	b := generateRandomElements(10)
	require.Len(t, b, 10)
	for _, v := range b {
		assert.Greater(t, v, 0)
	}
}

func TestMaximum(t *testing.T) {
	assert.Equal(t, 0, maximum(nil))
	assert.Equal(t, 0, maximum([]int{}))
	assert.Equal(t, 42, maximum([]int{42}))
	assert.Equal(t, 9, maximum([]int{1, 5, 3, 9, 2, 8, 4, 6, 7}))
	assert.Equal(t, 7, maximum([]int{7, 7, 7, 7}))
}

func TestMaxChunks(t *testing.T) {
	assert.Equal(t, 0, maxChunks(nil))
	assert.Equal(t, 0, maxChunks([]int{}))
	assert.Equal(t, 42, maxChunks([]int{42}))
	assert.Equal(t, 5, maxChunks([]int{1, 5, 3}))
	assert.Equal(t, 8, maxChunks([]int{1, 2, 3, 4, 5, 6, 7, 8}))
	assert.Equal(t, 100, maxChunks([]int{1, 2, 3, 4, 5, 6, 7, 8, 100, 9, 10}))

	data := testData(10_000)
	require.NotEmpty(t, data)
	assert.Equal(t, maximum(data), maxChunks(data))
}
