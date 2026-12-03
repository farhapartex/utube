# one env per database: make migrate-diff db=write|read name=<migration_name>

data "external_schema" "write" {
  program = ["go", "run", "./cmd/atlas-loader", "-db", "write"]
}

data "external_schema" "read" {
  program = ["go", "run", "./cmd/atlas-loader", "-db", "read"]
}

locals {
  # throwaway Postgres that Atlas starts to replay existing migrations and compute the diff
  dev = "docker://postgres/18/dev?search_path=public"
}

env "write" {
  src = data.external_schema.write.url
  dev = local.dev

  migration {
    dir    = "file://migrations/write"
    format = goose
  }

  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}

env "read" {
  src = data.external_schema.read.url
  dev = local.dev

  migration {
    dir    = "file://migrations/read"
    format = goose
  }

  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}
