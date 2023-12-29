### Building and Installing the dbscanner Binary
To build and install the dbscanner binary, execute the following commands in your terminal:

```bash
make build
sudo make install
```

These commands will compile the source code and place the dbscanner binary at the required path.

### Running the Tool
Before running the tool, ensure you've set the environment variable `DBSCANNER_CONFIGDIR` to the directory containing the configuration files (`scanner.toml` and `rules.toml`). Then, execute the following command:

```bash
dbscanner --help
```

### Dumping PII Data
To configure the tool for dumping Personally Identifiable Information (PII) data, modify the fields in the scanner.toml file according to your requirements:

```toml
# Scanner configuration
samplesize = 5000
sampling_counter = 5
rdbms_rowcounter = 10

# PostgreSQL Configuration
postgresql_user = "postgres"
postgresql_password = "password"
postgresql_port = 5432

# MySQL Configuration
mysql_user = "shady"
mysql_password = "password"
mysql_host = "localhost"
mysql_port = 3306
```
In the `scanner.toml` file, adjust the database credentials (username, password, host, and port) as needed for both PostgreSQL and MySQL databases to ensure proper PII scanning and handling.

Feel free to adjust the values in the configuration file according to your specific database setup and requirements.

## Examples
```bash
dbscanner detectdbs
```
![https://github.com/CloudDefenseAI/DSPM/blob/master/assets/images/listdbs.png?raw=true](https://github.com/CloudDefenseAI/DSPM/blob/master/assets/images/listdbs.png?raw=true)

```bash
dbscanner showpiidata --dbms mysql --dbname classicmodels
```
![https://github.com/CloudDefenseAI/DSPM/blob/master/assets/images/mysql1.png?raw=true](https://github.com/CloudDefenseAI/DSPM/blob/master/assets/images/mysql1.png?raw=true)

```bash
dbscanner listdatabases --dbms mysql
dbscanner listdatabases --dbms postgresql
dbscanner listdatabases --dbms mongodb
```
![https://github.com/CloudDefenseAI/DSPM/blob/master/assets/images/showdatabases.png?raw=true](https://github.com/CloudDefenseAI/DSPM/blob/master/assets/images/showdatabases.png?raw=true)

```bash
dbscanner listtables --dbms mysql --dbname classicmodels
dbscanner listtables --dbms postgresql --schemaname public --dbname dvdrental
```
![https://github.com/CloudDefenseAI/DSPM/blob/master/assets/images/listtables.png?raw=true](https://github.com/CloudDefenseAI/DSPM/blob/master/assets/images/listtables.png?raw=true)

```bash
dbscanner showpiidata --dbms postgresql --dbname dvdrental --schemaname public
```
![https://github.com/CloudDefenseAI/DSPM/blob/master/assets/images/postgrespii.png?raw=true](https://github.com/CloudDefenseAI/DSPM/blob/master/assets/images/postgrespii.png?raw=true)
