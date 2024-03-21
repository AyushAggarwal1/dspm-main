package piiscanner

import (
	"fmt"
	"regexp"

	"github.com/clouddefenseai/dbscanner/cmd/scanner"
	"github.com/clouddefenseai/dbscanner/pkg/utils"
	log "github.com/sirupsen/logrus"
)

func RunRegexRule(item string,rule scanner.DetectionRule)bool{
	re := regexp.MustCompile(rule.Regex)
	return re.MatchString(item)
}

func DetectPiiData(data []interface{}, rules *scanner.Rules) []string{
	allRules := rules.Rules
	var piiData []string
	for _,rule := range allRules{
		for _,item := range data{
			itemString := fmt.Sprintf("%v",item)
			matchStatus := RunRegexRule(itemString,rule)
			
			if matchStatus{
				message := rule.Description + "-> "+itemString
				piiData = append(piiData,utils.MaskString(itemString))
				log.Info(message)
			}
		}
	}
	return piiData
}

func DetectPiiString(data string,rules* scanner.Rules)*scanner.DetectionRule{
	allRules := rules.Rules
	for _,rule := range allRules{
		matchStatus := RunRegexRule(data,rule)
		if matchStatus{
			return &rule
		}
	}
	return nil
}