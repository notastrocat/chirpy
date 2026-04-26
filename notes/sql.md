# SQL Notes

- these are not really for SQL the language - I know enough to get work done for this simple app.
- these are rather for the PostgreSQL + Goose + SQLC specific stuff. I get qualms whenever I start afresh w/ this stack of technologies. They often have troubles getting setup.
- for instance, I faced a lot of issues with just installing the latest version of SQLC because devs added a *directive* which conflicts w/ some other packages (standard or othterwise, not sure).
- then, I wasted a day to configure the DB layer in my Docker images because the username of the spawned container is always __root__ but that doesn't even let me enter to the PostgreSQL CLI prompt.
- then, migrations are a whole new thing for me. I was stupid enough to run a _down_ migration after modifying the table schema, instead of using an _up_ migration (alongwith an `ALTER TABLE` command). But, that's more of my incompetence rather than a problem w/ using a new technology.
- 
