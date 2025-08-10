package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"sync"

	"gopkg.in/natefinch/lumberjack.v2"
)

func main() {
	initLog()

	http.HandleFunc("/", handler)

	log.Printf("ListenAndServe")
	http.ListenAndServe(":8000", nil)
}

func initLog() {
	logRotator := &lumberjack.Logger{
		Filename:   "app.log",
		MaxSize:    20,       
		MaxBackups: 7,       
		MaxAge:     7,         
		Compress:   true,     
	}

	multiWriter := io.MultiWriter(os.Stdout, logRotator)
	log.SetOutput(multiWriter)

	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func handler(w http.ResponseWriter, r *http.Request) {
	req, err := loadRequest(r.Body)
	if err != nil {
		log.Printf("Recv Error: %v", err)
		w.WriteHeader(500)
		return
	}

	rst, err := makeWav(req)
	if err != nil {
		log.Printf("Make Wav Error: %v", err)
		w.WriteHeader(500)
		return
	}

	w.Header().Add("Content-Type", "audio/wav")
	n, err := w.Write(rst)
	if err != nil {
		log.Printf("Write Error: %v", err)
		w.WriteHeader(500)
		return
	}

	log.Printf("Handle Success, Req: %v Rst Len: %v", req.ToPrintReq(), n)
	w.WriteHeader(200)
}

func loadRequest(body io.ReadCloser) (*LegadoReq, error) {
	defer body.Close()

	bytes, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}

	m := map[string]string{}
	err = json.Unmarshal(bytes, &m)
	if err != nil {
		return nil, err
	}

	return CreateLegadoReqFromMap(m)
}

func makeWav(req *LegadoReq) ([]byte, error) {
	wavs := make([][]byte, len(req.Texts))

	var wg sync.WaitGroup
	for i, text := range req.Texts {
		wg.Add(1)
		go func(idx int, t string) {
			defer wg.Done()
			var err error
			wavs[idx], err = convert(t, req.ChatName, req.Speed)
			if err != nil {
				log.Printf("Process Part Fail, err: %v", err)
			}
		}(i, text)
	}
	wg.Wait()

	rst, err := MergeWAVBytes(wavs)
	if err != nil {
		return nil, err
	}

	return rst, nil
}
