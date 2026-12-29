package main

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestConcurrentRegistryAndUserStateAccess(t *testing.T) {
	prefix := fmt.Sprintf("concurrent-%d", time.Now().UnixNano())
	target, err := CreateUser("target", prefix+"-target")
	if err != nil {
		t.Fatal(err)
	}

	const workers = 32
	var wg sync.WaitGroup
	wg.Add(workers + 1)

	go func() {
		defer wg.Done()
		for i := 0; i < workers; i++ {
			if err := target.PostTweet(fmt.Sprintf("tweet-%d", i)); err != nil {
				t.Errorf("PostTweet() error = %v", err)
				return
			}
		}
	}()

	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()

			user, err := CreateUser("user", fmt.Sprintf("%s-%d", prefix, i))
			if err != nil {
				t.Errorf("CreateUser() error = %v", err)
				return
			}
			if err := user.PostTweet("hello"); err != nil {
				t.Errorf("PostTweet() error = %v", err)
				return
			}
			if err := user.Follow(target.user_id); err != nil {
				t.Errorf("Follow() error = %v", err)
				return
			}
			if _, err := user.GetNewsFeed(); err != nil {
				t.Errorf("GetNewsFeed() error = %v", err)
				return
			}
			if err := user.UnFollow(target.user_id); err != nil {
				t.Errorf("UnFollow() error = %v", err)
			}
		}(i)
	}

	wg.Wait()
}
