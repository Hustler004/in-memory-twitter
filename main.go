package main

import (
	"fmt"
	"sync"
	"time"
)

type User struct {
	name      string
	user_id   string
	followers map[string]bool
	following map[string]bool
	tweets    []*Tweet
	mu        sync.RWMutex
}

type Users struct {
	registeredUser map[string]*User
	mu             sync.RWMutex
}

func NewUsers() *Users {
	return &Users{registeredUser: make(map[string]*User)}
}

func (s *Users) getUser(id string) (*User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.registeredUser[id]
	return user, ok
}

var users = NewUsers()

func CreateUser(name string, user_id string) (*User, error) {
	users.mu.Lock()
	defer users.mu.Unlock()

	if _, ok := users.registeredUser[user_id]; ok {
		return nil, fmt.Errorf("user %q already exists", user_id)
	}

	user := &User{
		name:      name,
		user_id:   user_id,
		followers: make(map[string]bool),
		following: make(map[string]bool),
	}
	users.registeredUser[user_id] = user
	return user, nil
}

func (U *User) Follow(user_id string) error {
	if err := ValidateCaller(U.user_id); err != nil {
		return err
	}

	if U.user_id == user_id {
		return fmt.Errorf("self follow is not allowed")
	}

	target, ok := users.getUser(user_id)
	if !ok {
		return fmt.Errorf("user %q not found", user_id)
	}

	unlock := lockUserPair(U, target)
	defer unlock()

	if U.following[user_id] {
		return fmt.Errorf("already following %s", user_id)
	}
	U.following[user_id] = true
	target.followers[U.user_id] = true

	return nil
}

func (U *User) UnFollow(user_id string) error {
	if err := ValidateCaller(U.user_id); err != nil {
		return err
	}

	target, ok := users.getUser(user_id)
	if !ok {
		return fmt.Errorf("user %q not found", user_id)
	}

	unlock := lockUserPair(U, target)
	defer unlock()

	if !U.following[user_id] {
		return fmt.Errorf("not following %s", user_id)
	}
	delete(U.following, user_id)
	delete(target.followers, U.user_id)
	return nil
}

type Tweet struct {
	user_id   string
	content   string
	likes     int
	comments  int
	createdAt time.Time
}

func NewTweet(user_id string, content string) *Tweet {

	return &Tweet{user_id: user_id, content: content, likes: 0, comments: 0, createdAt: time.Now()}
}

func (U *User) PostTweet(content string) error {
	if err := ValidateCaller(U.user_id); err != nil {
		return err
	}
	if content == "" {
		return fmt.Errorf("can't post an empty tweet")
	}
	U.mu.Lock()
	defer U.mu.Unlock()
	newTweet := NewTweet(U.user_id, content)
	U.tweets = append(U.tweets, newTweet)
	return nil
}

func (U *User) GetNewsFeed() ([]*Tweet, error) {
	if err := ValidateCaller(U.user_id); err != nil {
		return nil, err
	}

	U.mu.RLock()
	following := make([]string, 0, len(U.following))
	for id := range U.following {
		following = append(following, id)
	}
	U.mu.RUnlock()

	var tweetList []*Tweet
	for _, id := range following {
		conn, ok := users.getUser(id)
		if !ok {
			continue
		}

		conn.mu.RLock()
		tweetList = append(tweetList, conn.tweets...)
		conn.mu.RUnlock()
	}

	return tweetList, nil
}

func lockUserPair(a, b *User) func() {
	if a == b {
		a.mu.Lock()
		return a.mu.Unlock
	}

	if a.user_id < b.user_id {
		a.mu.Lock()
		b.mu.Lock()
		return func() {
			b.mu.Unlock()
			a.mu.Unlock()
		}
	}

	b.mu.Lock()
	a.mu.Lock()
	return func() {
		a.mu.Unlock()
		b.mu.Unlock()
	}
}

func ValidateCaller(user_id string) error {
	if _, ok := users.getUser(user_id); !ok {
		return fmt.Errorf("User doesn't exist")
	}
	return nil
}
