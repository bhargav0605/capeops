package superhero

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

// get super hero by id
func FetchSuperHero(id int) {
	body, err := callAPI(fmt.Sprintf("/id/%d.json", id))
	if err != nil {
		log.Println("error calling id: ", err)
	}

	if err != nil {
		log.Fatalln("response can not be read.")
	}
	log.Println("body is (parsed): ", string(body))
}

// get all super hero ids
func GetAllSuperHeroID() {
	ids := make([]Hero, 0)
	body, err := callAPI("/all.json")
	if err != nil {
		log.Println("error calling all: ", err)
	}

	// unmarshling of json
	if err := json.Unmarshal(body, &ids); err != nil {
		log.Println("decode heroes: ", err)
		return
	}
	log.Println("total superhero available: ", len(ids))
	// for _, hero := range ids {
	// 	log.Println(hero.ID)
	// }
}

// common functions calls the api
func callAPI(path string) ([]byte, error) {
	baseURL := os.Getenv("SUPERHERO")
	if baseURL == "" {
		return nil, fmt.Errorf("SUPERHERO URL must be set")
	}

	resp, err := http.Get(baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", path, resp.Status)
	}
	return io.ReadAll(resp.Body)
}
