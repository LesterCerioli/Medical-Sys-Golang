#!/bin/sh

# Lista de variáveis obrigatórias
for VAR in DB_HOST DB_PORT DB_USER DB_PASSWORD DB_NAME DB_TIMEZONE; do
  if [ -z "$(eval echo \$$VAR)" ]; then
    echo "Error: $VAR is not set"
    exit 1
  fi
done

# Iniciar a aplicação
exec ./app
