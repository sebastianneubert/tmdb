# tmdb - The movie db CLI tool

[![Tests](https://github.com/sebastianneubert/tmdb/actions/workflows/tests.yml/badge.svg)](https://github.com/sebastianneubert/tmdb/actions/workflows/tests.yml)

CLI tool to discover hidden gems in your streaming libraries. Fetches data from TMDB and your streaming services to 
help you find movies and shows you might have missed. 

## Example

```bash
tmdb actor "Leonardo DiCaprio"
```
![Movies with Leonardo DiCaprio on the configured streaming services, with rating, genres, role and links](docs/example.png)

## Build and Install

```bash
go build -o tmdb cmd/main.go # or make build

./tmdb
```

## Setup

1. Get an API key from TMDB: https://www.themoviedb.org/settings/api
2. Run `tmdb config init`. It asks for your API key and preferences, based on `.env.example`, and stores them in
   `~/.config/tmdb/.env`, on Windows in `%AppData%\tmdb\.env`. From then on `tmdb` works from every folder.
   If there is no config yet, the first `tmdb` command in a terminal offers to do this for you.
3. Adjust your preferences any time with `tmdb config set`, or by editing that file:

    ```dotenv
    # tmdb version 0.7.0
    # list all providers of your region: tmdb config providers
    PROVIDERS="Netflix,Disney Plus,Wow,Rtl+,AmazonPrime"
    # country code, for streaming providers and age ratings. It also sets the language of titles and descriptions.
    # List all: tmdb config regions
    REGION=DE
    # language of titles, descriptions and genre names, if it should not be the one of REGION. List all: tmdb config languages
    # TMDB_LANGUAGE=en
    MIN_RATING=7.5
    MIN_VOTES=1000
    API_TIMEOUT_SECONDS=20
    # hide movies with an age rating above this age, 0 = off
    # MAX_AGE=12
    # optional: override the TMDb API base URL (default https://api.themoviedb.org/3)
    # API_BASE_URL=https://api.themoviedb.org/3
    # DEBUG=true
    ```

### Where tmdb looks for its config

1. `.env` in the current folder
2. `.env` in the config folder, see below
3. environment variables and defaults (environment variables always override values from a file)

| | Linux and macOS | Windows |
|---|---|---|
| Config | `~/.config/tmdb/.env` | `%AppData%\tmdb\.env` |
| [Saved responses](#saved-responses) | `~/.cache/tmdb` | `%LocalAppData%\tmdb` |

`$XDG_CONFIG_HOME` and `$XDG_CACHE_HOME` replace `~/.config` and `~/.cache`, on Windows `%AppData%` and `%LocalAppData%`.

A `.env` file is only used if it starts with the header `# tmdb version x.y.z`. This makes sure that a `.env` of
another project is never read by accident. `tmdb config init` writes the header for you. The header is also checked
for compatibility: files from a newer tmdb or from a too old tmdb are not used, and tmdb tells you to run
`tmdb config init`.

If you already have a `.env` from an older version, add `# tmdb version 0.7.0` as its first line, or run `tmdb config init`.
Set `DEBUG=true` to see which file is used. `tmdb --version` shows the installed version.

### Show and change settings

```bash
tmdb config get                                   # the config file in use, all settings and where they were set
tmdb config get region                            # only the value
tmdb config set region BE
tmdb config set providers "Netflix,Disney Plus"
tmdb config set language ""                       # use the language of the region again
tmdb config set api-key                           # asks for the key
```

`config set` shows the file, the old and the new value, and asks before it saves (not with `--yes`, or if the input is not a terminal). It
checks the value and only changes this setting in the config file in use, comments and all other lines stay
the same. The settings are `region`, `language`, `providers`, `min-rating`, `min-votes`, `max-age`, `include-unrated`,
`timeout`, `api-base-url`, `debug` and `api-key`; the names in the file (`MIN_RATING`) work too. The flags `--region` and `--language` never change the file, they only apply to one call.

## Usage

```bash
# Show top rated movies filtered by your .env settings or cli options
./tmdb top --min-rating 6.0

# Show top rated movies filtered by release year
./tmdb top --year 2020 --genre comedy

# list the genres in your language (or in another one: --region FR, --language en)
# --genre accepts these names, the English names (comedy, crime, ...) and the genre ID
./tmdb config genres

# list the values for your config, the ones in use are marked
./tmdb config providers   # streaming providers in your region
./tmdb config regions     # regions with streaming providers, and their language
./tmdb config languages   # languages for TMDB_LANGUAGE and --language

# complete commands and flags with the tab key, here for zsh (also bash, fish, powershell)
source <(./tmdb config completion zsh)

# show popular movies
./tmdb popular --genre action

# Show filmographies of a specific actor
./tmdb actor "Nicolas Cage"

# List popular actors
./tmdb actor

# Search for actors with partial name match and show all options
./tmdb actor "tom"

# Select specific actor from multiple results by index
./tmdb actor "Megan Fox" 1

# Search for movies with "star" in the title like Star Wars, Star Trek, etc.
./tmdb search star

# Also list the movies that were filtered out, and why (works for search and actor)
./tmdb search star -v

# Show top rated shows
./tmdb shows --min-rating 8.0
```

`top` and `shows` are sorted by the TMDb rating, `popular` by the popularity on TMDb. Ratings are always those of TMDb,
its API has no IMDb ratings.

`top`, `popular` and `shows` load at most the first 100 titles that match your filters and show up to 40 of them. So a
title that is not listed can still be available: use stricter filters, or look for it with `tmdb search`. `top` and
`popular` tell you if they found fewer than 40 movies and stopped before all were checked.

## Language

`REGION` is a country code. It selects the streaming providers and age ratings, and also the language of titles,
descriptions and genre names: `REGION=AT` means German, `BE` Dutch, `CL` Spanish. Regions whose language has hardly any
texts on TMDb are shown in English. `tmdb config regions` lists all regions with their language.

`TMDB_LANGUAGE` overrides the language, for example for English titles with German providers:

```dotenv
REGION=DE
TMDB_LANGUAGE=en
```

`tmdb config languages` lists all values. Every command also has the flags `--region` (`-r`) and `--language` (`-l`):

```bash
tmdb search matrix --language fr            # French titles, streaming providers of your REGION
tmdb top --region US --language de          # German titles, streaming providers in the US
```

`--language` comes before `TMDB_LANGUAGE`, and the language of the region is only used if neither is set. For
`tmdb config genres` the region only selects the language, so there `--region` also comes before `TMDB_LANGUAGE`.

Titles and descriptions are looked up in this order, for example with German (`de`) and the region `AT`:

1. the text for this language and region (`de-AT`)
2. the text in this language (`de`)
3. the English text

If the original title is a different one, it is shown after the title. Genre names that are missing are shown in English.

## Why is a movie not shown?

`search` and `actor` tell you how many movies each filter removed. `--verbose` (`-v`) also lists the 20 of them with
the most votes, all reasons, and where they are available to stream, rent or buy:

```bash
tmdb search hecke -v --min-rating 6
```
![Seven movies that were filtered out, each with rating, votes, the reasons and where it is available](docs/filtered-out.png)

In the summary every movie counts once, with the first reason. `-v` needs up to one extra API request per listed movie.

## Age Rating Filter

`top`, `popular`, `search` and `actor` can hide movies with a too high age recommendation:

```bash
# only movies rated FSK 12 or lower (ratings of your --region, default DE)
./tmdb top --max-age 12

# same for every command, set MAX_AGE=12 in your .env to make it the default
./tmdb popular --max-age 6 --genre animation
```

- The age rating is taken from TMDb's release data of the watch region (`--region`), e.g. FSK for `DE`, MPA/BBFC for `US`/`GB`. If a movie has several releases with different ratings, the strictest one counts.
- While the filter is active, every listed movie shows its age rating (e.g. `age 12+`) if one is known.
- Movies without an age rating in that region are hidden as well. Use `--include-unrated` (or `INCLUDE_UNRATED=true`) to show them anyway.
- Non-numeric ratings are mapped to ages: `G`/`U` = 0, `PG` = 10, `PG-13` = 13, `R` = 17, `NC-17` = 18.
- `--max-age 0` (the default) switches the filter off.
- `top` and `popular` let TMDb filter by age first, which finds more movies with fewer requests. But TMDb cannot search for ratings that do not officially exist in a country, so movies with such an entry are missing. In a check of 28 regions this affected mainly `FR` (about one in seven movies, rated `U` or `10`) and single movies in `AT`, `CZ`, `KR`, `PL` and `TW`. None were missing in `DE`, `US` and `GB`.
- With `--include-unrated` TMDb cannot filter by age, because it would leave out the unrated movies. Then only the first 100 movies are checked.

## Actor Command - Multiple Results

When searching for an actor that returns multiple results (e.g., "Tom" returns multiple actors named Tom):

1. **Without index**: Shows a list of matching actors
   ```bash
   tmdb actor "tom"
   ```
   ![The 15 most popular actors named Tom, with the movies and shows they are known for](docs/actor-list.png)

2. **With index**: Directly selects and fetches filmography for a specific actor
   ```bash
   tmdb actor "tom" 1        # Fetch Tom Cruise filmography
   tmdb actor "tom" 3        # Fetch Tom Holland filmography
   ```

The index is the number shown in the list. The order can change, because it depends on the current popularity on TMDb.

### Saved responses

tmdb keeps the responses of TMDb in `~/.cache/tmdb`, on Windows in `%LocalAppData%\tmdb`, for as long as TMDb says that
they are valid. That is usually a few hours, sometimes only minutes, and never more than a day. A repeated command is much faster
then. Expired files are deleted automatically.

```bash
./tmdb top --no-cache       # ask TMDb again, works with every command
./tmdb config clear-cache   # delete all saved responses, asks first (not with --yes)
```

## Missing Features

- [x] caching of API responses to reduce load times and API calls
- [ ] "fomo" command. List movies leaving streaming services soon.
- [x] generate .env file with setup command (`tmdb config init`)
- [x] list possible streaming services