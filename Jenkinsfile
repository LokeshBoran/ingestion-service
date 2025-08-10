pipeline {
    agent any
    environment {
        GO_VERSION = '1.20'
    }
    stages {
        stage('Checkout') {
            steps {
                checkout scm
            }
        }
        stage('Setup Go') {
            steps {
                sh 'wget https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz'
                sh 'sudo tar -C /usr/local -xzf go${GO_VERSION}.linux-amd64.tar.gz'
                sh 'export PATH=$PATH:/usr/local/go/bin'
            }
        }
        stage('Install swag') {
            steps {
                sh '/usr/local/go/bin/go install github.com/swaggo/swag/cmd/swag@latest'
            }
        }
        stage('Generate Swagger docs') {
            steps {
                sh '/usr/local/go/bin/swag init -g internal/api/server.go -o docs'
            }
        }
        stage('Build') {
            steps {
                sh '/usr/local/go/bin/go build ./...'
            }
        }
        stage('Test') {
            steps {
                sh '/usr/local/go/bin/go test ./...'
            }
        }
        stage('Docker Build') {
            steps {
                sh 'docker build -t ingestion-service .'
            }
        }
    }
}