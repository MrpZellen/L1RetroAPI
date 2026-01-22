package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	router := gin.Default()

	godotenv.Load(".env")

	uri := os.Getenv("DBURL")

	client, _ := mongo.Connect(options.Client().ApplyURI(uri))

	coll := client.Database("VideoGameCollector").Collection("games")
	userColl := client.Database("VideoGameCollector").Collection("users")

	type Game struct {
		Title     string  `json:"title"`
		Year      string  `json:"year"`
		Genre     string  `json:"genre"`
		Platform  string  `json:"platform"`
		Rating    float32 `json:"rating"`
		Owner     string  `json:"owner"`
		Condition string  `json:"condition"`
	}

	type User struct {
		Email         string `json:"email"`
		Password      string `json:"password"`
		Name          string `json:"name"`
		StreetAddress string `json:"streetAddress"`
	}
	//----------------------
	//|    USER ROUTES     |
	//----------------------

	router.POST("/user", func(c *gin.Context) {
		email := c.PostForm("email")
		password := c.PostForm("password")
		name := c.PostForm("name")
		streetAddress := c.PostForm("streetAddress")

		newUser := User{
			Email:         email,
			Password:      password,
			Name:          name,
			StreetAddress: streetAddress,
		}

		res, err := userColl.InsertOne(context.TODO(), newUser)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("\n Inserted User: \n %s", res.InsertedID)

		c.JSON(201, res)
	})

	router.PATCH("/user/:email", func(c *gin.Context) {
		userEmail := c.Param("email")
		userPass := c.PostForm("oldPassword")

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
		}

		oldRes := make(map[string]string)
		oldUser := userColl.FindOne(context.TODO(), bson.M{"email": userEmail})
		oldUser.Decode(oldRes)

		if isExistsPatch(c, "title") {
			oldRes["title"] = c.PostForm("title")
		}
		if isExistsPatch(c, "year") {
			oldRes["year"] = c.PostForm("year")
		}
		if isExistsPatch(c, "genre") {
			oldRes["genre"] = c.PostForm("genre")
		}

		var result User
		res := userColl.FindOneAndUpdate(context.TODO(), bson.M{"email": userEmail}, bson.M{
			"email":         oldRes["email"],
			"password":      oldRes["password"],
			"name":          oldRes["name"],
			"streetAddress": oldRes["streetAddress"],
		}).Decode(&result)

		fmt.Printf("\n Updated Result: \n %s", res)

		c.JSON(204, result)

	})

	//----------------------
	//|    GAME ROUTES     |
	//----------------------

	//get A game
	router.GET("/games/user/:email", func(c *gin.Context) {
		searchedUser := c.Param("email")

		userEmail := c.DefaultQuery("email", "")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.DefaultQuery("password", "")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
		}

		results := make(map[string]string)
		res, err := coll.Find(context.TODO(), bson.M{"owner": searchedUser})
		if err != nil {
			log.Fatal(err)
		}
		res.Decode(results)

		fmt.Printf("\n Retrived Results: \n %s", results)

		c.JSON(201, results)
	})

	//get a game by game title
	router.GET("/games/title/:title", func(c *gin.Context) {
		searchedTitle := c.Param("title")

		userEmail := c.DefaultQuery("email", "")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.DefaultQuery("password", "")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
		}

		results := make(map[string]string)
		res, err := coll.Find(context.TODO(), bson.M{"title": searchedTitle})
		if err != nil {
			log.Fatal(err)
		}
		res.Decode(results)

		fmt.Printf("\n Retrived Results: \n %s", results)

		c.JSON(201, results)
	})

	// Make A Game Route, /games
	router.POST("/games", func(c *gin.Context) {
		title := c.PostForm("title")
		year := c.PostForm("year")
		genre := c.PostForm("genre")
		platform := c.PostForm("platform")
		rating, _ := strconv.ParseFloat(c.PostForm("rating"), 32)
		condition := c.PostForm("condition")

		userEmail := c.PostForm("email")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.PostForm("password")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
		}

		newGame := Game{
			Title:     title,
			Year:      year,
			Genre:     genre,
			Platform:  platform,
			Rating:    float32(rating),
			Owner:     userEmail,
			Condition: condition,
		}

		res, err := coll.InsertOne(context.TODO(), newGame)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("\n Inserted Result: \n %s", res.InsertedID)

		c.JSON(201, res)
	})

	// Full Shift A Game, /games/{gameId}
	router.PUT("/games/:gameId", func(c *gin.Context) {
		gameId := c.Param("gameId")
		gid, _ := primitive.ObjectIDFromHex(gameId)
		title := c.PostForm("title")
		year := c.PostForm("year")
		genre := c.PostForm("genre")
		platform := c.PostForm("platform")
		rating, _ := strconv.ParseFloat(c.PostForm("rating"), 32)
		fmt.Printf(title, year, genre, platform, rating)

		condition := c.PostForm("condition")

		userEmail := c.PostForm("email")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.PostForm("password")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
		}

		var result Game
		res := coll.FindOneAndUpdate(context.TODO(), bson.M{"_id": gid}, bson.M{
			"title":     title,
			"year":      year,
			"genre":     genre,
			"platform":  platform,
			"rating":    float32(rating),
			"owner":     userEmail,
			"condition": condition,
		}).Decode(&result)

		fmt.Printf("\n Updated Result: \n %s", res)

		c.JSON(204, result)
	})

	// Part Shift A Game, /games/{gameId}
	router.PATCH("/games/:gameId", func(c *gin.Context) {
		gameId := c.Param("gameId")
		gid, _ := primitive.ObjectIDFromHex(gameId)

		userEmail := c.PostForm("email")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.PostForm("password")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
		}

		oldRes := make(map[string]string)
		oldGame := coll.FindOne(context.TODO(), bson.M{"_id": gid})
		oldGame.Decode(oldRes)

		if isExistsPatch(c, "title") {
			oldRes["title"] = c.PostForm("title")
		}
		if isExistsPatch(c, "year") {
			oldRes["year"] = c.PostForm("year")
		}
		if isExistsPatch(c, "genre") {
			oldRes["genre"] = c.PostForm("genre")
		}
		if isExistsPatch(c, "platform") {
			oldRes["platform"] = c.PostForm("platform")
		}
		if isExistsPatch(c, "rating") {
			oldRes["rating"] = c.PostForm("rating")
		}
		if isExistsPatch(c, "owner") {
			oldRes["owner"] = c.PostForm("owner")
		}
		if isExistsPatch(c, "condition") {
			oldRes["condition"] = c.PostForm("condition")
		}

		var result Game
		res := coll.FindOneAndUpdate(context.TODO(), bson.M{"_id": gid}, bson.M{
			"title":     oldRes["title"],
			"year":      oldRes["year"],
			"genre":     oldRes["genre"],
			"platform":  oldRes["platform"],
			"rating":    oldRes["rating"],
			"owner":     oldRes["owner"],
			"condition": oldRes["condition"],
		}).Decode(&result)

		fmt.Printf("\n Updated Result: \n %s", res)

		c.JSON(204, result)
	})

	// Remove A Game, /games/{gameId}
	router.DELETE("/games/:gameId", func(c *gin.Context) {
		gameId := c.Param("gameId")
		gid, _ := primitive.ObjectIDFromHex(gameId)

		userEmail := c.PostForm("email")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.PostForm("password")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
		}

		var result Game
		coll.FindOneAndDelete(context.TODO(), gid)

		fmt.Printf("\n Deleted Result: \n %s", gameId)

		c.JSON(200, result)
	})

	router.Run(":3030")
}

func isExistsPatch(c *gin.Context, valueItem string) bool {
	if value, exists := c.GetPostForm(valueItem); exists {
		fmt.Printf("Value exists: %s\n", value)
		return true
	} else {
		fmt.Println("Value does not exist")
		return false
	}
}

func checkUser(coll *mongo.Collection, userEmail string, userPass string) bool {
	var retrievedUser map[string]string
	user := coll.FindOne(context.TODO(), userEmail)
	user.Decode(retrievedUser)

	if retrievedUser["password"] != userPass {
		return false
	}

	return true
}
