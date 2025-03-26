# 基于OpenJDK8镜像构建Docker镜像
FROM tomcat:8.5.69-jdk8-openjdk

# 将war文件复制到镜像中的指定位置
COPY $PWD/hfpcfca.war /usr/local/tomcat/webapps/

# 容器对外开放的端口号
#EXPOSE 8080

# 启动Tomcat
CMD ["catalina.sh", "run"]
