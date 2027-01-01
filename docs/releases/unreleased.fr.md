<!-- Notes en français de la prochaine version. À renommer <version>.fr.md lors de la coupe. -->

## Ajouté

- **Montants en dinars tunisiens, dinars algériens et dollars canadiens (#1821).** L'onboarding
  proposait déjà ces trois devises, mais le calcul ne les connaissait pas et affichait des
  FCFA. Une organisation qui avait choisi l'une d'elles est restée en FCFA : un administrateur
  doit choisir de nouveau la devise sur la page de quantification (plan Pro), ou par l'API
  (`PUT /analytics/financial/currency`) sur tous les plans.

## Modifié

- **Chaque taux de change a maintenant une date et une source (#2000).** La table intégrée
  utilisait des approximations arrondies pour cinq devises. Tous ses taux viennent désormais
  d'InforEuro, les taux mensuels de la Commission européenne, pour janvier 2027, croisés avec
  la parité fixe du franc CFA. Les montants affichés dans ces devises bougent une fois : dollar
  américain -3,1 %, naira -9,6 %, dirham +0,1 %, cedi -23,7 %, rand -4,4 %. Le montant en
  dollars affiché à côté de chaque montant bouge aussi. Si `XAF_USD_RATE` est défini, il
  remplace le taux du dollar de la table : ce montant en dollars ne bouge pas, et une
  organisation en dollars est elle aussi convertie à ce taux, alors que la dernière version
  utilisait 600 pour ses propres montants. Les montants en FCFA et en euros ne changent pas,
  les montants enregistrés non plus, et un rapport du conseil déjà généré garde son taux. Le
  taux est maintenant écrit en entier là où il est cité (il était coupé à trois décimales).
- **Un montant n'apparaît que si vous l'avez saisi (#1880).** Un risque a une perte annuelle dès
  qu'il a un montant de perte et une fréquence annuelle. Les valeurs fixes par criticité
  disparaissent du registre, de l'onglet Financier, des tableaux de bord, des exports, du
  SmartScore et du rapport du conseil. Sans saisie, le risque est « Non quantifié ». Les totaux
  indiquent le nombre de risques additionnés (« 3 risques sur 12 chiffrés »). Les montants se
  saisissent et s'affichent dans la devise de votre organisation. Le taux, sa date et sa source
  figurent dans l'onglet Financier du risque, dans la méthodologie et dans les rapports du
  conseil et de direction.
- **Les SmartScores bougent une fois, parce que le modèle change (#1880).** Le facteur
  financier ne compte plus un montant que personne n'a saisi : il est « Non mesuré » et son
  poids passe aux autres facteurs. Un risque critique autour de 75 passe à environ 72 et peut
  devenir « élevé » ; un risque faible autour de 24 passe à environ 27 et peut devenir
  « moyen ». Les scores enregistrés sont recalculés au premier démarrage, et chaque risque
  affiche son score précédent à côté du nouveau. Le score principal (probabilité × impact ×
  criticité de l'actif) ne change pas.

## Ce que vous verrez après la mise à jour

- L'exposition affichée baisse. Elle disparaît si aucun montant n'a été saisi.
- Les rapports du conseil déjà générés n'affichent plus de total et portent la mention
  « Montant retiré (ancienne méthode) ». Leur texte ne change pas : un montant qui y est écrit
  reste visible et peut venir d'une valeur fixe par criticité. Les fichiers déjà générés dans
  la bibliothèque de rapports ne sont pas réécrits. Un tel brouillon ne peut plus être
  approuvé. Générez un nouveau rapport pour voir l'exposition calculée sur vos montants.
- L'évolution de l'exposition depuis le trimestre précédent reste vide tant qu'aucun relevé
  comparable n'existe.
- La migration 0099 ajoute des colonnes et ne supprime rien.
