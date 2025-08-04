### Stock And Crypto Portfolio Tracker

Uses [Alpha Vantage](https://www.alphavantage.co) to get stock prices

#### Set Up

```
$ cp dev.env .env
// set relevant values in .env
```

#### Run

```
$ go run main.go
```

#### Deployment to [Fly.io](https://fly.io/)

```
/// first time set-up
$ flyctl launch // this will generate the fly.toml file
$ flyctl secrets set DB_URL=<db-url>
$ flyctl secrets set API_KEY=<api-key>
$ flyctl secrets set APP_MODE=production


$ flyctl deploy
```

#### Resources

- [Deployment](https://fly.io/docs/getting-started/golang/)
