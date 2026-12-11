package main

func main() {
	db, err := OpenDB()
	if err != nil {
		panic(err)
	}
	defer db.Close()
}
