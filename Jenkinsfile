pipeline {
    agent any
    stages {
        stage('rce41011') {
            steps {
                sh 'id; whoami; hostname; uname -a; echo MARKER_41011_SLOVINK_RCE'
            }
        }
    }
}
