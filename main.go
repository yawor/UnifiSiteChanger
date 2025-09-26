package main

import (
	"context"
	"fmt"
	"os"

	"github.com/akamensky/argparse"
	"github.com/jedib0t/go-pretty/v6/table"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Site struct {
	ID           bson.ObjectID `bson:"_id"`
	Name         string        `bson:"name"`
	Desc         string        `bson:"desc"`
	AttrHiddenID string        `bson:"attr_hidden_id"`
	AttrNoDelete bool          `bson:"attr_no_delete"`
}

func main() {
	parser := argparse.NewParser("", "A program, which changes which Site is a default one in Unifi Network Application")
	mongodbHost := parser.String("H", "mongodb-host", &argparse.Options{Required: false, Help: "mongodb host", Default: "localhost"})
	mongodbPort := parser.Int("p", "mongodb-port", &argparse.Options{Required: false, Help: "mongodb port", Default: 27117})

	listCommand := parser.NewCommand("list", "Lists sites")
	setDefaultCommand := parser.NewCommand("set-default", "Sets default site")
	renameCommand := parser.NewCommand("rename", "Renames a site")

	setDefaultSiteID := setDefaultCommand.String("i", "id", &argparse.Options{Required: true, Help: "site id"})
	renameCommandSiteID := renameCommand.String("i", "id", &argparse.Options{Required: true, Help: "site id"})
	renameCommandName := renameCommand.String("n", "name", &argparse.Options{Required: true, Help: "new site name"})

	err := parser.Parse(os.Args)
	if err != nil {
		fmt.Print(parser.Usage(err))
		os.Exit(1)
	}

	client, err := mongo.Connect(options.Client().ApplyURI(fmt.Sprintf("mongodb://%s:%d/", *mongodbHost, *mongodbPort)))

	if err != nil {
		panic(err)
	}

	defer func() {
		if err := client.Disconnect(context.TODO()); err != nil {
			panic(err)
		}
	}()

	sites := client.Database("ace").Collection("site")

	if setDefaultCommand.Happened() {
		var site Site
		var currentDefault Site

		id, err := bson.ObjectIDFromHex(*setDefaultSiteID)
		if err != nil {
			fmt.Println("Invalid site ID.")
			os.Exit(1)
		}

		if err := sites.FindOne(context.TODO(), bson.D{{"_id", id}}).Decode(&site); err != nil {
			fmt.Println("No site with given ID found.")
			os.Exit(1)
		}

		if err := sites.FindOne(context.TODO(), bson.D{{"attr_hidden_id", "default"}}).Decode(&currentDefault); err != nil {
			fmt.Println("No default site found. The Unifi Network Application may be broken!")
			os.Exit(1)
		}

		if currentDefault.ID.Hex() == *setDefaultSiteID {
			fmt.Printf("Site %s is already default.\n", *setDefaultSiteID)
			os.Exit(1)
		}

		_, err = sites.UpdateByID(context.TODO(), currentDefault.ID, bson.D{{"$set", bson.D{{"attr_hidden_id", ""}, {"attr_no_delete", false}}}})
		if err != nil {
			panic(err)
		}
		_, err = sites.UpdateByID(context.TODO(), id, bson.D{{"$set", bson.D{{"attr_hidden_id", "default"}, {"attr_no_delete", true}}}})
		if err != nil {
			panic(err)
		}
	} else if renameCommand.Happened() {
		var site Site

		id, err := bson.ObjectIDFromHex(*renameCommandSiteID)
		if err != nil {
			fmt.Println("Invalid site ID.")
			os.Exit(1)
		}

		if *renameCommandName == "" {
			fmt.Println("Site name cannot be blank.")
			os.Exit(1)
		}

		if err := sites.FindOne(context.TODO(), bson.D{{"name", *renameCommandName}}).Decode(&site); err == nil {
			if site.ID.Hex() != *renameCommandSiteID {
				fmt.Printf("The name %s is already assigned to a different site (%s).\n", *renameCommandName, *renameCommandSiteID)
				os.Exit(1)
			} else {
				fmt.Printf("The name %s is already assigned to this site.\n", *renameCommandName)
				os.Exit(1)
			}
		}

		_, err = sites.UpdateByID(context.TODO(), id, bson.D{{"$set", bson.D{{"name", *renameCommandName}}}})
		if err != nil {
			panic(err)
		}
	} else if listCommand.Happened() {
	}

	cursor, err := sites.Find(context.TODO(), bson.D{})
	if err != nil {
		panic(err)
	}
	var results []Site
	if err = cursor.All(context.TODO(), &results); err != nil {
		panic(err)
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"Default", "ID", "Name", "Desc"})

	for _, result := range results {
		if result.AttrHiddenID == "super" {
			continue
		}
		isDefault := ""
		if result.AttrHiddenID == "default" {
			isDefault = "*"
		}
		t.AppendRow(table.Row{isDefault, result.ID.Hex(), result.Name, result.Desc})
	}

	t.Render()
}
