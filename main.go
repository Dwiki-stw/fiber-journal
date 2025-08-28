package main

func main() {
	app, conf, _ := Bootstrap()

	err := app.Listen(conf.Server.Host + ":" + conf.Server.Port)
	if err != nil {
		panic(err)
	}
}
