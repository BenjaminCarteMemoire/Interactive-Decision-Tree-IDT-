<head>
    <title>Test IDT</title>
    <link rel="stylesheet" href="css/IDT.css" type="text/css">
    <link href='https://fonts.googleapis.com/css?family=Roboto' rel='stylesheet'>
</head>
<div id="idt_container"></div>
<?php

include_once "vendor/autoload.php";

echo '<pre>';
echo file_get_contents( "../examples/tree.json" );
echo '</pre>';
?>
<script id="json_tree">
    const IDT_TREE = <?php echo file_get_contents( "../examples/tree.json" ) ?>;
</script>
<script src="main-DhRqLcRi.js"></script>
