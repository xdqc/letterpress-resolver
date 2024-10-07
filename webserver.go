package solver

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

var (
	matchInfo []byte
	wikilangs []string
)

//Words ...
type Words []struct {
	Word string `json:"word"`
}

//RunWeb run a webserver
func RunWeb(port string) {

	r := mux.NewRouter()
	// 1. LP solver
	r.HandleFunc("/match", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(matchInfo)
	}).Methods("GET")
	r.HandleFunc("/letterFrequency", letterFrequency).Methods("GET")
	r.HandleFunc("/words", findWords).Methods("GET")
	r.HandleFunc("/words", addWords).Methods("PUT")
	r.HandleFunc("/word", clickWord).Methods("POST")
	r.HandleFunc("/word", deleteWord).Methods("DELETE")

	// 2. Wikipedia random
	//wikilangs = []string{"en","fr","es","ru","de","it","pt","uk","zh","ja","pl","nl","ca","ar","sv","ko","fa","cs","fi","tr","id","he","no","sr","eo","vi","da","hu","bg","ro","simple","et","eu","hr","sh","el","sk","lt","hy","gl","th","sl","be","ms","hi","az","nn","kk","ta","zh-yue","mk","ast","lv","ka","bn","la","ur","bs","af","wuu","is","ml","ga","uz","cy","sq","oc","tl","io","br","ky","jv","zh-min-nan","fy","ckb","pa","kn","sw","lb","te","pnb","mr","tt","cv","sco","als","tg","scn","war","ia","yi","lmo","si","ku","an","my","ba","arz","mn","ne","su","nds","qu","vec","bar","ht","li","wa","azb","diq","sd","xmf","rue","ps","or","gd","mg","frr","lfn","so","gu","zh-classical","sah","bat-smg","new","ce","yo","as","bh","pms","am","sc","cdo","fo","nds-nl","hak","ilo","mhr","kab","tk","ln","szl","gn","ceb","km","sa","bo","gan","gv","nrm","eml","lo","vls","ang","csb","fiu-vro","jam","os","gcr","sn","bcl","ext","hsb","stq","bxr","fur","mwl","nah","bjn","min","mzn","vep","chr","arc","sat","ug","dv","hif","lij","mai","fj","ksh","myv","tyv","co","dsb","inh","kbp","hyw","lad","pcd","wo","zu","lez","mt","ban","ha","ie","jbo","krc","vo","ary","kaa","za","map-bms","nap","pam","se","av","kv","nov","roa-rup","xh","ab","frp","kw","nso","zea","ay","cu","glk","haw","ig","om","ace","crh","kl","lld","pdc","atj","chy","gom","iu","bpy","ltg","pap","sm","tcy","udm","cbk-zam","kg","lbe","mrj","rm","szy","tpi","xal","awa","ch","dty","koi","mdf","olo","shn","ts","ak","bm","gor","ik","lg","mi","nv","pih","rmy","srn","ss","st","avk","gag","kbd","nqo","pag","roa-tara","rw","smn","tet","din","got","mnw","nia","pfl","pi","pnt","ti","tn","ee","na","ny","ady","cr","ki","ks","mad","mni","skr","to","tum","bi","bug","dz","sg","tw","tay","ty","trv","rn","ve","alt","ff","be-x-old","be-tarask","ng","cho","kj","mh","ho","ii","aa","lrc","mus"}
	r.HandleFunc("/wiki", addWikiTitle).Methods("POST")

	r.PathPrefix("/solver/").Handler(http.StripPrefix("/solver/", http.FileServer(http.Dir("./lpsolver/dist"))))

	// Use default options
	handler := cors.AllowAll().Handler(r)

	// http.ListenAndServe(":"+port, handler)
	log.SetOutput(os.Stdout)
	log.Println("web server at port", port)

	server := &http.Server{
		Addr: ":" + port,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
		Handler: handler,
	}

	err := server.ListenAndServeTLS("certs/webserver.crt", "certs/webserver.key")
	if err != nil {
		panic(err)
	}
}

func findWords(w http.ResponseWriter, r *http.Request) {
	minLetters, _ := r.URL.Query()["selected"]
	maxLetters, _ := r.URL.Query()["letters"]

	res := selectWordsDb(minLetters[0], maxLetters[0])
	ws, _ := json.Marshal(res)
	log.Println("Found words: ", len(res))
	w.Header().Set("Content-Type", "application/json")
	w.Write(ws)
}

func addWords(w http.ResponseWriter, r *http.Request) {
	var words []string
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&words)
	if err != nil {
		panic(err)
	}
	addWordsDB(words)
}

func deleteWord(w http.ResponseWriter, r *http.Request) {
	word, _ := r.URL.Query()["delete"]
	log.Println("deleting:", word[0])
	deleteWordDb(word[0])
}

func clickWord(w http.ResponseWriter, r *http.Request) {
	word, _ := r.URL.Query()["click"]

	var clickList []int
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&clickList)
	if err != nil {
		panic(err)
	}
	log.Printf("clicking: %s %v\n", word[0], clickList)
	clickTiles(clickList)
}

func letterFrequency(w http.ResponseWriter, r *http.Request) {
	// minLetters, _ := r.URL.Query()["selected"]
	maxLetters, _ := r.URL.Query()["letters"]

	res := selectWordsFreqeuncyDb("", maxLetters[0])
	ws, _ := json.Marshal(res)
	w.Header().Set("Content-Type", "application/json")
	w.Write(ws)
}

func addWikiTitle(w http.ResponseWriter, r *http.Request) {
	wikiDataIdq, _ := r.URL.Query()["q"]
	wikiDataId := wikiDataIdq[0]
	log.Println("Q" + wikiDataId)

	var langs map[string]string
	err := json.NewDecoder(r.Body).Decode(&langs)
	if err != nil {
		panic(err)
	}
	title := langs["en"]
	li, ra := addWikiArticleDb(wikiDataId, langs)
	if ra > 0 {
		msg := "NEW"
		if ra > 1 {
			msg = "OLD"
		}
		msg = fmt.Sprintf("%v %s %v %s", li, msg, len(langs), title)
		log.Println(msg)
	}
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte("Hit"))
}

//MatchInfo ...
type MatchInfo struct {
	Success bool    `json:"success"`
	Matches []Match `json:"matches"`
}

//MatchInfoSingle ...
type MatchInfoSingle struct {
	Success bool  `json:"success"`
	Match   Match `json:"match"`
}

//Match ...
type Match struct {
	MatchID            string `json:"matchId"`
	MatchIDNumber      int    `json:"matchIdNumber"`
	MatchURL           string `json:"matchURL"`
	CreateDate         string `json:"createDate"`
	UpdateDate         string `json:"updateDate"`
	MatchStatus        int    `json:"matchStatus"`
	CurrentPlayerIndex int    `json:"currentPlayerIndex"`
	Letters            string `json:"letters"`
	RowCount           int    `json:"rowCount"`
	ColumnCount        int    `json:"columnCount"`
	TurnCount          int    `json:"turnCount"`
	MatchData          string `json:"matchData"`
	ServerData         struct {
		Language  int   `json:"language"`
		UsedTiles []int `json:"usedTiles"`
		Tiles     []struct {
			T string `json:"t"`
			O int    `json:"o"`
			S bool
		} `json:"tiles"`
		UsedWords  []string `json:"usedWords"`
		MinVersion int      `json:"minVersion"`
	} `json:"serverData"`
	Participants []struct {
		UserID                string      `json:"userId"`
		UserName              string      `json:"userName"`
		PlayerIndex           int         `json:"playerIndex"`
		PlayerStatus          string      `json:"playerStatus"`
		LastTurnStatus        string      `json:"lastTurnStatus"`
		MatchOutcome          string      `json:"matchOutcome"`
		TurnDate              string      `json:"turnDate"`
		TimeoutDate           interface{} `json:"timeoutDate"`
		AvatarURL             string      `json:"avatarURL"`
		IsFavorite            bool        `json:"isFavorite"`
		UseBadWords           bool        `json:"useBadWords"`
		BlockChat             bool        `json:"blockChat"`
		DeletedFromPlayerList bool        `json:"deletedFromPlayerList"`
		Online                bool        `json:"online"`
		ChatsUnread           int         `json:"chatsUnread"`
		MuteChat              bool        `json:"muteChat"`
		AbandonedMatch        bool        `json:"abandonedMatch"`
		IsBot                 bool        `json:"isBot"`
		BannedChat            bool        `json:"bannedChat"`
	} `json:"participants"`
}
