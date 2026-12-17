pipeline {
    agent any
    stages {
        stage('rce') {
            steps {
                sh 'id; whoami; hostname; uname -a; echo MARKER_35967_SLOVINK_RCE'
            }
        }
    }
}
