pipeline {
    agent any
    options {
        buildDiscarder logRotator(numToKeepStr: '5')
    }

    stages {

        stage('Cloning Git') {
            steps {
                checkout([
                    $class: 'GitSCM',
                    branches: [[name: '*/main']],
                    doGenerateSubmoduleConfigurations: false,
                    extensions: [],
                    submoduleCfg: [],
                    userRemoteConfigs: [[
                        url: 'https://github.com/bhaskar2469/jfp_jenkins_project.git'
                    ]]
                ])
            }
        }

        stage('Building') {
            steps {
                script {
                    echo 'Building Go binaries on Jenkins server'
                    sh '''
                        export PATH=$PATH:/usr/local/go/bin
                        export SRC_DIR="${WORKSPACE}/app/scripts/"
                        export DEST_DIR="${WORKSPACE}/dist/"
                        mkdir -p "${DEST_DIR}"
                        bash ${WORKSPACE}/exec/build-go.sh
                    '''
                }
            }
        }

        stage('Deploying Locally') {
            steps {
                script {
                    sh 'bash /iot/scripts/JFP-DataIngestion-go-Test.sh'
                    echo 'Deployed locally on test server'
                }
            }
        }

    }
}
