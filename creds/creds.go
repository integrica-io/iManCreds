package creds

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"bufio"
	"os"
	"unicode"
	
	"github.com/zalando/go-keyring"
	"golang.org/x/term"
)

const appName string = "cloudimanage.com"

// Credentials holds the authentication details required for cloudimanage.com.
type Credentials struct {
	CustomerNo 		string	`json:"cn"`
	ClientID 		string	`json:"ci"`	
	ClientSecret	string	`json:"cs"`
	UserEmail		string	`json:"ue"`
	Username		string	`json:"un"`
	Password		string	`json:"p"`
}

// GetCredentials retrieves, decodes, and unmarshals the stored credentials
// for the given username from the system keyring.
func GetCredentials(username string)(Credentials, error){
	var creds Credentials
	encoded, err := keyring.Get(appName, username)
	if err != nil {
		return creds, fmt.Errorf("keyRingGet, username: %s, err: %w", username, err)
	}

 	decoded, err := base64.StdEncoding.DecodeString(encoded)
    if err != nil {
        return creds, fmt.Errorf("decodeBase64 %w", err)
    }
    if err := json.Unmarshal(decoded, &creds); err != nil {
    	return creds, fmt.Errorf("unmarshal, username: %s, %w", username, err)
    }
    return creds, nil
}


// SetCredentials interactively prompts the user for credential fields,
// validates the input, and saves the encoded credentials to the system keyring.
func SetCredentials()error{
	var creds Credentials

	prompts := []struct{
		name   string
		secret bool
		target *string
	}{
	    {"CustomerNo", false, &creds.CustomerNo},
	    {"ClientID", false, &creds.ClientID},
	    {"ClientSecret", true, &creds.ClientSecret},
	    {"UserEmail", false, &creds.UserEmail},
	    {"Username", false, &creds.Username},
	    {"Password", true, &creds.Password},
	}

	for i := 0; i < len(prompts);{
		fmt.Printf("%s: ",prompts[i].name)
		var input string
		var err error
		if prompts[i].secret{
			input, err = readSecret()
			if err != nil {
				return fmt.Errorf("readSecret, %w", err)
			}
		} else {
			input, err = inputScanner()
	      	if err != nil {
	      		return fmt.Errorf("inputScanner, %w",err)
	      	}			
		}

       	if err := isValidInput(input); err != nil {
        	fmt.Println(err)
         	continue
        }
        *prompts[i].target = input
        i++
	}
	
	bytesJson, err := json.Marshal(creds)
	if err != nil {
		return fmt.Errorf("jsonMarshal, %w", err)
	}
	
	encoded := base64.StdEncoding.EncodeToString(bytesJson)
	
	if err := keyring.Set(appName, creds.Username, encoded); err != nil {
	    return fmt.Errorf("keyRing %w", err)		
	}	
	return nil
}

func inputScanner()(string,error){
	scanner := bufio.NewReader(os.Stdin)
	input, err := scanner.ReadString('\n')
	input = strings.ReplaceAll(input, "\n", "")
	input = strings.ReplaceAll(input, "\t", "")
	if err != nil {
		return input ,fmt.Errorf("inputScanner, %w", err)
	}
	return input, nil
}

func isValidInput(input string)error{
	if input == "" || strings.ContainsFunc(input, unicode.IsSpace){
		return fmt.Errorf("invalid cannot be blank or contain whitespace")
	}
	return nil
}

func readSecret() (string, error) {
	bytePassword, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return "", err
	}
	return string(bytePassword), nil
}