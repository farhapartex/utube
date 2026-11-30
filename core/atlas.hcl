data "external_schema" "gorm" {
  program = ["go", "run", "./cmd/atlas-loader"]
}

env "local" {
  src = data.external_schema.gorm.url

  # throwaway Postgres that Atlas starts to replay existing migrations and compute the diff
  dev = "docker://postgres/18/dev?search_path=public"

  migration {
    dir    = "file://migrations"
    format = goose
  }

  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}
