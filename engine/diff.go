package engine

import (
	"encoding/json"
	"reflect"
)

type ResponseDiffOracle struct {
	VolatileKeys []string
}

func (o *ResponseDiffOracle) DetectBOLA(ownerBody, attackerBody []byte) (bool, error) {
	var ownerMap, attackerMap map[string]interface{}

	if err := json.Unmarshal(ownerBody, &ownerMap); err != nil {
		return false, err
	}
	if err := json.Unmarshal(attackerBody, &attackerMap); err != nil {
		return false, err
	}

	o.stripVolatile(ownerMap)
	o.stripVolatile(attackerMap)

	// If the JSON maps match exactly after stripping volatile data, BOLA is likely present
	return reflect.DeepEqual(ownerMap, attackerMap), nil
}

func (o *ResponseDiffOracle) stripVolatile(data map[string]interface{}) {
	for key, value := range data {
		for _, volatileKey := range o.VolatileKeys {
			if key == volatileKey {
				delete(data, key)
			}
		}
		if nestedMap, ok := value.(map[string]interface{}); ok {
			o.stripVolatile(nestedMap)
		}
	}
}
