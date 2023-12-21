package utils


func GetAllKeysFromJSON(data interface{}) []interface{} {
    var values []interface{}
    switch value := data.(type) {
    case map[string]interface{}:
        for _, v := range value {
            nestedValues := GetAllKeysFromJSON(v)
            values = append(values, nestedValues...)
        }
    case []interface{}:
        for _, v := range value {
            nestedValues := GetAllKeysFromJSON(v)
            values = append(values, nestedValues...)
        }
    default:
        values = append(values, value)
    }

    return values
}
