#!/bin/bash

function join_by {
  local d=${1-} f=${2-}
  if shift 2; then
    printf %s "$f" "${@/#/$d}"
  fi
}

echo "Generating config."

read -r -a args <<< "$1"

if ! command -v ${args[0]} >/dev/null 2>&1
then
    echo "\"${args[0]}\" command not found, generation stopped."
    exit 1
fi

if [ ! -d "$2" ]; then
    echo "arch-wiki docs not found, generation stopped."
    exit 1
fi

echo "{" > ./config/config.json
echo "    \"command\": [\"$(join_by "\",\"" ${args[@]})\"]," >> ./config/config.json
echo "    \"arch-wiki-path\": \"$2\"" >> ./config/config.json
echo "}" >> ./config/config.json
echo "Generation complete."
