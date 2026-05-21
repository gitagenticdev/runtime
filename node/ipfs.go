package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
)

type PinataClient struct {
	jwt string
}

func NewPinataClient() *PinataClient {
	return &PinataClient{jwt: os.Getenv("PINATA_JWT")}
}

type pinResponse struct {
	IpfsHash string `json:"IpfsHash"`
}

func (p *PinataClient) PinFile(data []byte, name string) (string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile("file", name)
	if err != nil {
		return "", err
	}
	part.Write(data)
	// Add pinata metadata
	meta, _ := json.Marshal(map[string]any{"name": name})
	w.WriteField("pinataMetadata", string(meta))
	w.Close()

	req, _ := http.NewRequest("POST", "https://api.pinata.cloud/pinning/pinFileToIPFS", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+p.jwt)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("pinata: %s", body)
	}
	var pr pinResponse
	json.NewDecoder(resp.Body).Decode(&pr)
	return pr.IpfsHash, nil
}

func (p *PinataClient) PinJSON(v any, name string) (string, error) {
	payload := map[string]any{
		"pinataContent":  v,
		"pinataMetadata": map[string]string{"name": name},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, _ := http.NewRequest("POST", "https://api.pinata.cloud/pinning/pinJSONToIPFS", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.jwt)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("pinata: %s", b)
	}
	var pr pinResponse
	json.NewDecoder(resp.Body).Decode(&pr)
	return pr.IpfsHash, nil
}

func (p *PinataClient) Unpin(cid string) error {
	req, _ := http.NewRequest("DELETE", "https://api.pinata.cloud/pinning/unpin/"+cid, nil)
	req.Header.Set("Authorization", "Bearer "+p.jwt)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("pinata: %s", b)
	}
	return nil
}

func (p *PinataClient) GetCID(cid string) ([]byte, error) {
	req, _ := http.NewRequest("GET", "https://gateway.pinata.cloud/ipfs/"+cid, nil)
	req.Header.Set("Authorization", "Bearer "+p.jwt)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pinata: status %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}
