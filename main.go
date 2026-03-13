package main

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var templates = template.Must(template.ParseGlob("templates/*.html"))
var collection *mongo.Collection

// CONNECT MONGODB
func connectDB() {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))

	if err != nil {
		panic(err)
	}

	collection = client.Database("studygen").Collection("questions")

	fmt.Println("MongoDB Connected")
}

// GET RANDOM QUESTION
func getQuestion(subject string, qtype string, marks string) bson.M {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	match := bson.M{
		"subject": subject,
		"type":    qtype,
	}

	if qtype == "descriptive" {
		match["marks"] = marks
	}

	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: match}},
		bson.D{{Key: "$sample", Value: bson.D{{Key: "size", Value: 1}}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)

	if err != nil {
		panic(err)
	}

	var results []bson.M
	cursor.All(ctx, &results)

	if len(results) == 0 {

		return bson.M{
			"question": "No question found",
		}

	}

	return results[0]
}

// HOME
func homeHandler(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "index.html", nil)
}

// LOGIN
func loginHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method == "POST" {

		username := r.FormValue("username")
		password := r.FormValue("password")

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		userCollection := collection.Database().Collection("users")

		filter := bson.M{
			"username": username,
			"password": password,
		}

		var result bson.M

		err := userCollection.FindOne(ctx, filter).Decode(&result)

		if err != nil {
			fmt.Println("Invalid login")
			templates.ExecuteTemplate(w, "login.html", "Invalid username or password")
			return
		}

		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	templates.ExecuteTemplate(w, "login.html", nil)
}

// register
func registerHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method == "POST" {

		username := r.FormValue("username")
		password := r.FormValue("password")

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		userCollection := collection.Database().Collection("users")

		user := bson.M{
			"username": username,
			"password": password,
		}

		_, err := userCollection.InsertOne(ctx, user)

		if err != nil {
			fmt.Println(err)
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	templates.ExecuteTemplate(w, "register.html", nil)
}

// DASHBOARD
func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "dashboard.html", nil)
}

// QUESTION PAGE
func questionHandler(w http.ResponseWriter, r *http.Request) {

	subject := r.URL.Query().Get("subject")
	qtype := r.URL.Query().Get("type")
	marks := r.URL.Query().Get("marks")

	question := getQuestion(subject, qtype, marks)

	var options []string

	// safely convert options from MongoDB
	if opts, ok := question["options"].(bson.A); ok {
		for _, o := range opts {
			options = append(options, fmt.Sprint(o))
		}
	}

	userAnswer := ""

	if r.Method == "POST" {
		userAnswer = r.FormValue("user_answer")
	}

	data := struct {
		Subject    string
		Question   string
		Expected   string
		UserAnswer string
		Type       string
		Options    []string
	}{
		subject,
		fmt.Sprint(question["question"]),
		fmt.Sprint(question["expected_answer"]),
		userAnswer,
		fmt.Sprint(question["type"]),
		options,
	}

	templates.ExecuteTemplate(w, "question.html", data)

}
func main() {

	connectDB()

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/dashboard", dashboardHandler)
	http.HandleFunc("/question", questionHandler)

	fmt.Println("Server running at http://localhost:8080")

	http.ListenAndServe(":8080", nil)

}
