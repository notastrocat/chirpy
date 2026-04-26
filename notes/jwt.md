# JWT

- I still am kind of not fully aware about the internal workings of these, even though I've used these before in a few front-end projects.
- I know _when_ to use them, exactly _where_ in code to make the calls to JWT APIs - both in front-end as well as back-end - now that I've created this service. You know, the general flow ofJWTs and stuff.
- for a deeper understanding, I need to brush-up on MACs, HMACs, crypto basics.
---
- Here are the list of things I _do_ know about JWTs: -
i. JWTs are cryptographically signed JSON objects that contain information about an authenticated user.
ii. Once the token is created by a server, the data in the token can't be changed without the server being aware of it. For eg,
	- When your server issues a JWT to Bob, Bob can use that token to make requests as Bob to your API. Bob won't be able to change the token to make requests as Alice.
	- Which is incredibly cool from a security PoV.

iii. JWTs are not encrypted. Anyone who has the token can read the data (like the expiry and the user id) in the token. This is why you should never store sensitive information in a JWT. It's just a way to authenticate a user.
	- check out [this](JWT.io) to play-around w/ some dummy data and it also shows the life-cycle of a JWT.

iv. One of the main benefits of JWTs is that they're _stateless_. The server doesn't need to keep track of which users are logged in via JWT. The server just needs to issue a JWT to a user and the user can use that JWT to authenticate themselves. Statelessness is _fast_ and _scalable_ because your server doesn't need to consult a database to see if a user is currently logged in.
v. JWTs can't be **revoked**. Which is exactly why they _must_ be short-lived. This may create a poor user-experience since we don't want the users to log-in every 15 mins.
vi. As a solution, we have something called a _Refresh_ token. These are statful and long-lived. The best part, they **can** be revoked. In-fact, they're _meant_ to be revoked in case your access token is stolen, misplaced or just otherwise. Refresh tokens' sole job is to be enable you to create a new access token. They **cannot** be used to access data!
