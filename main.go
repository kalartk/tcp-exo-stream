package main

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

// file spec (config) definitions
type FileServer struct{}

// tcp connexion establishment
func (fs *FileServer) start() error {
	listener, err := net.Listen("tcp", ":3000")
	if err != nil {
		log.Println("1", err)
		return err
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("2", err)
			return err
		}

		go fs.readFile(conn)

	}
}

// read data comming in on the tcp conn
func (fs *FileServer) readFile(conn net.Conn) {
	buf := new(bytes.Buffer)
	for {
		var size int64

		//getting size of byte from the sender
		err := binary.Read(conn, binary.BigEndian, &size)
		if err != nil {
			log.Println("3", err)
			return
		}

		n, err := io.CopyN(buf, conn, size)
		if err != nil {
			log.Println("4", err)
			return
		}

		fmt.Println(buf.Bytes())
		fmt.Printf("read %d bytes from net\n", n)
	}
}

// sending test bytes over the same tcp net
func sendFile(size int64) {
	buf := make([]byte, size)

	_, err := io.ReadFull(rand.Reader, buf)
	if err != nil {
		log.Println("5", err)
		return
	}

	conn, err := net.Dial("tcp", ":3000")
	if err != nil {
		log.Println(err)
		return
	}
	// send size of byte to the receiver
	err = binary.Write(conn, binary.BigEndian, size)
	if err != nil {
		log.Println("ajouter", err)
	}

	n, err := io.CopyN(conn, bytes.NewBuffer(buf), size)
	if err != nil {
		log.Println("6", err)
		return
	}

	fmt.Printf("write %d bytes over the net\n", n)
}

func main() {

	go func() {
		time.Sleep(time.Second * 4)
		sendFile(120000)
	}()

	srv := &FileServer{}
	err := srv.start()
	if err != nil {
		fmt.Println("erreur connection")
		log.Fatal(err)
	}
}
