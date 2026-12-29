package main

import (
	"fmt"
	"time"
)

type User struct {
	name      string
	user_id   string
	followers map[string]bool
	following map[string]bool
	tweets    []*Tweet
}

var registeredUser = make(map[string]*User)

func CreateUser(name string, user_id string) (*User, error) {
	if _, ok := registeredUser[user_id]; ok {
		return nil, fmt.Errorf("User already exists!")
	}
	registeredUser[user_id] = &User{name: name, user_id: user_id, followers: make(map[string]bool), following: make(map[string]bool)}
	return registeredUser[user_id], nil
}

func (U *User) Follow(user_id string) error {

	if err := ValidateCaller(user_id); err != nil {
		return err
	}

	if U.user_id == user_id {
		return fmt.Errorf("Self follow not allowed!")
	}

	if _, ok := registeredUser[user_id]; !ok {
		return fmt.Errorf("User which is to be followed, not found!!")
	}

	if isFollower, ok := registeredUser[user_id].followers[U.user_id]; ok && isFollower == true {
		return fmt.Errorf("Already following %s", user_id)
	}
	U.following[user_id] = true
	registeredUser[user_id].followers[U.user_id] = true

	return nil
}

func (U *User) UnFollow(user_id string) error {

	if err := ValidateCaller(user_id); err != nil {
		return err
	}

	if _, ok := registeredUser[user_id]; !ok {
		return fmt.Errorf("User which is to be unfollowed, not found!!")
	}
	if isFollower, ok := registeredUser[user_id].followers[U.user_id]; ok && isFollower == false {
		return fmt.Errorf("Already not following %s", user_id)
	}
	delete(U.following, user_id)
	delete(registeredUser[user_id].followers, U.user_id)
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
		return fmt.Errorf("can't post empty tweet")
	}
	newTweet := NewTweet(U.user_id, content)
	U.tweets = append(U.tweets, newTweet)
	return nil
}

func (U *User) GetNewsFeed() ([]*Tweet, error) {
	if err := ValidateCaller(U.user_id); err != nil {
		return nil, err
	}
	var tweetList []*Tweet

	for conn_id, ok := range U.following {
		if ok {
			conn := registeredUser[conn_id]
			for _, tweet := range conn.tweets {
				tweetList = append(tweetList, tweet)
			}
		}
	}

	return tweetList, nil
}

func ValidateCaller(user_id string) error {
	if _, ok := registeredUser[user_id]; !ok {
		return fmt.Errorf("User doesn't exist")
	}
	return nil
}
