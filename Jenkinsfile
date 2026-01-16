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
        GO_VERSION = '1.20'
        DOCKER_IMAGE = "golang:${GO_VERSION}-alpine"
    }

    stages {
        stage('Setup') {
            agent {
                docker {
                    image "${DOCKER_IMAGE}"
                    args '-v $HOME/.cache/go-build:/root/.cache/go-build -v $HOME/go/pkg/mod:/go/pkg/mod'
                }
            }
            steps {
                sh 'go version'
            }
        }

        stage('Dependencies') {
            agent {
                docker {
                    image "${DOCKER_IMAGE}"
                    args '-v $HOME/.cache/go-build:/root/.cache/go-build -v $HOME/go/pkg/mod:/go/pkg/mod'
                }
            }
            steps {
                sh 'go mod download'
                sh 'go mod verify'
            }
        }

        stage('Format Check') {
            agent {
                docker {
                    image "${DOCKER_IMAGE}"
                    args '-v $HOME/.cache/go-build:/root/.cache/go-build -v $HOME/go/pkg/mod:/go/pkg/mod'
                }
            }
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
            agent {
                docker {
                    image "${DOCKER_IMAGE}"
                    args '-v $HOME/.cache/go-build:/root/.cache/go-build -v $HOME/go/pkg/mod:/go/pkg/mod'
                }
            }
            steps {
                sh 'go vet ./...'
            }
        }

        stage('Tests') {
            agent {
                docker {
                    image "${DOCKER_IMAGE}"
                    args '-v $HOME/.cache/go-build:/root/.cache/go-build -v $HOME/go/pkg/mod:/go/pkg/mod'
                }
            }
            steps {
                sh 'go test -v ./...'
            }
        }

        stage('Build') {
            agent {
                docker {
                    image "${DOCKER_IMAGE}"
                    args '-v $HOME/.cache/go-build:/root/.cache/go-build -v $HOME/go/pkg/mod:/go/pkg/mod'
                }
            }
            steps {
                sh 'go build -v ./...'
            }
        }

        stage('Release') {
            agent {
                docker {
                    image "${DOCKER_IMAGE}"
                    args '-v $HOME/.cache/go-build:/root/.cache/go-build -v $HOME/go/pkg/mod:/go/pkg/mod'
                }
            }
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
