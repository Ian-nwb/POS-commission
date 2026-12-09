package repositories

import "go.mongodb.org/mongo-driver/v2/mongo/options"

func optsUpsert() options.Lister[options.UpdateOneOptions] {
	return options.UpdateOne().SetUpsert(true)
}
