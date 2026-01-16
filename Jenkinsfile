pipeline {
    agent any
    
    triggers {
        GenericTrigger(
            genericVariables: [
                [key: 'WEBHOOK_REF', value: '$.ref'],
                [key: 'WEBHOOK_REPO', value: '$.repository.path_with_namespace'],
                [key: 'WEBHOOK_COMMIT', value: '$.after'],
                [key: 'WEBHOOK_PUSHER', value: '$.user_name'],
                [key: 'WEBHOOK_TAG', value: '$.ref', regexpFilter: 'refs/tags/'],
                [key: 'WEBHOOK_BRANCH', value: '$.ref', regexpFilter: 'refs/heads/']
            ],
            causeString: 'Triggered by GitLab webhook from $WEBHOOK_PUSHER',
            token: 'cercalia-sdk-go-trigger',
            printContributedVariables: true,
            printPostContent: true,
            regexpFilterText: '$WEBHOOK_REF',
            regexpFilterExpression: '^(refs/heads/.*|refs/tags/v.*)$'
        )
    }
    
    options {
        timestamps()
        disableConcurrentBuilds()
    }
    
    environment {
        CERCALIA_API_KEY = credentials('cercalia-api-key')
        GIT_TAG = "${env.WEBHOOK_TAG ?: ''}"
        GIT_BRANCH = "${env.WEBHOOK_BRANCH ?: ''}"
        GOPROXY = 'https://proxy.golang.org,direct'
        GO_MODULE = 'github.com/cercalia/cercalia-sdk-go'
    }

    stages {
        stage('Setup') {
            steps {
                script {
                    def goHome = tool name: 'go-1.23', type: 'go'
                    env.PATH = "${goHome}/bin:${env.PATH}"
                    env.GOROOT = goHome
                }
                sh 'go version'
            }
        }

        stage('Dependencies') {
            steps {
                sh 'go mod download'
                sh 'go mod verify'
            }
        }

        stage('Format Check') {
            steps {
                sh '''
                    if [ -n "$(gofmt -s -l .)" ]; then
                        echo "Code is not formatted. Run 'gofmt -s -w .'"
                        gofmt -s -l .
                        exit 1
                    fi
                '''
            }
        }

        stage('Vet') {
            steps {
                sh 'go vet ./...'
            }
        }

        stage('Tests') {
            steps {
                sh 'go test -v -race ./...'
            }
        }

        stage('Build') {
            steps {
                sh 'go build -v ./...'
            }
        }

        stage('Release') {
            when {
                expression {
                    return (env.WEBHOOK_TAG ?: env.GIT_TAG ?: '').startsWith('v')
                }
            }
            steps {
                script {
                    def version = env.WEBHOOK_TAG ?: env.GIT_TAG
                    
                    sh """
                        echo "Publishing ${GO_MODULE}@${version} to Go Module Proxy..."
                        GOPROXY=https://proxy.golang.org go list -m ${GO_MODULE}@${version} || true
                        echo "Module should now be available at: https://pkg.go.dev/${GO_MODULE}@${version}"
                    """
                }
            }
        }
    }

    post {
        always {
            cleanWs()
        }
    }
}
