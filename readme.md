## U-tube

U-tube is a video sharing platform. I am building this as a part of my weekly practice. I do not have any aim to deploy this.
In this project I will build a backend with microservice architecture where I will use following technical tools:

* Language: Golang, Python (not sure, if I bring any agent use that time I might think of it)
* Framework: Gin with GORM
* Database: Postgres and MongoDB

## Core service

Commands to migrate database models:

```
Makefile commands
make migrate-diff name=create_users   # name is mandatory here and it's generate SQL from model changes (needs Docker running)
make migrate-new name=backfill_x      # empty file for hand-written SQL
make migrate-hash                     # run after editing a generated file
make migrate-lint                     # check the latest migration for dangerous changes
make migrate-up                       # apply pending migrations (uses core/.env)
make migrate-down                     # roll back the last one
make migrate-status                   # list applied and pending
```