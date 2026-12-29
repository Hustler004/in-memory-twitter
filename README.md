# In-Memory Twitter

A small Go machine-coding implementation of the core Twitter operations. All users, follow relationships, and tweets are stored in memory and are lost when the process exits.

## Operations

- `CreateUser(name, userID)` creates a user and returns an error if the ID is already registered.
- `(*User).PostTweet(content)` adds a tweet for that user.
- `(*User).Follow(userID)` and `(*User).UnFollow(userID)` manage follow relationships.
- `(*User).GetNewsFeed()` returns tweets from users the caller follows.

Example usage within this package:

```go
import "fmt"

alice, err := CreateUser("Alice", "alice")
if err != nil {
	panic(err)
}

bob, err := CreateUser("Bob", "bob")
if err != nil {
	panic(err)
}

if err := bob.PostTweet("Hello, world!"); err != nil {
	panic(err)
}
if err := alice.Follow("bob"); err != nil {
	panic(err)
}

feed, err := alice.GetNewsFeed()
if err != nil {
	panic(err)
}
fmt.Println("Tweets in feed:", len(feed))
```

## Concurrency

The registry mutex protects access to the user map. Each user's mutex protects their tweets and follow relationships. Operations that update two users acquire both user locks in user-ID order to avoid deadlocks.

## Run checks

```sh
go test ./...
go test -race ./...
```

## Current scope

The news feed contains tweets from followed users only; it does not include the caller's own tweets or guarantee newest-first ordering. There is no feed-size limit, persistence, or command-line interface.
