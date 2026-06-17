package collectors

import (
	"fmt"
"log"
	"golang.org/x/crypto/ssh"
)

func ExecuteCommand(host, username, password, command string) (string, error) {

	config := &ssh.ClientConfig{
		User: username,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	log.Println("Connecting to:", host)
	client, err := ssh.Dial("tcp", host+":22", config)
	if err != nil {
	log.Println("SSH Connection Failed:", err)
	return "", err
}

log.Println("SSH Connected Successfully")
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %v", err)
	}
	log.Println("Executing Command:", command)
	defer session.Close()

	output, err := session.Output(command)

	if err != nil {
		return "", fmt.Errorf("failed to execute command: %v", err)
	}
log.Println("Command Output:", string(output))
	return string(output), nil
}